package common

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/waldur/terraform-provider-waldur/internal/client"
)

// ResolveResourceUUID extracts the resource UUID from a marketplace order response.
func ResolveResourceUUID(orderRes *OrderDetails) string {
	if orderRes == nil {
		return ""
	}
	if orderRes.ResourceUuid != nil && *orderRes.ResourceUuid != "" {
		return *orderRes.ResourceUuid
	}
	if orderRes.MarketplaceResourceUuid != nil && *orderRes.MarketplaceResourceUuid != "" {
		return *orderRes.MarketplaceResourceUuid
	}
	return ""
}

// PendingOrderKey is the private state key under which Create records the order of
// a resource whose creation it stopped waiting for (timeout, cancellation). The next
// refresh reads it to adopt the resource once Waldur finishes the order, instead of
// losing track of it and ordering the resource again.
const PendingOrderKey = "pending_order_uuid"

// TerminationOrderKey is the private state key under which Delete records a
// termination order it stopped waiting for (timeout, API error, cancellation), so
// the next destroy resumes waiting for it instead of submitting a second
// termination, which Waldur refuses while the first is open.
const TerminationOrderKey = "termination_order_uuid"

// EncodePendingOrder returns the private state value for PendingOrderKey.
func EncodePendingOrder(orderUUID string) []byte {
	value, _ := json.Marshal(orderUUID)
	return value
}

// DecodePendingOrder returns the order UUID stored under PendingOrderKey, or "".
func DecodePendingOrder(value []byte) string {
	var orderUUID string
	if len(value) == 0 || json.Unmarshal(value, &orderUUID) != nil {
		return ""
	}
	return orderUUID
}

// GetOrder fetches a marketplace order once, without waiting for it.
func GetOrder(ctx context.Context, c *client.Client, orderUUID string) (*OrderDetails, error) {
	var res OrderDetails
	if err := c.GetURL(ctx, fmt.Sprintf("/api/marketplace-orders/%s/", orderUUID), &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// OrderState returns the state of an order, or "" when it carries none.
func OrderState(order *OrderDetails) string {
	if order == nil || order.State == nil {
		return ""
	}
	return *order.State
}

// IsWaitTimeout reports whether a wait ended only because its time ran out (the
// wait's own timeout or the context deadline), not because the order failed or
// the API returned an error.
func IsWaitTimeout(err error) bool {
	var timeoutErr *retry.TimeoutError
	if errors.As(err, &timeoutErr) {
		return timeoutErr.LastError == nil
	}
	return errors.Is(err, context.DeadlineExceeded)
}

// NullUnknownValues replaces every unknown value in the state, nested ones
// included, with a null of the same type. A create that ends without error must
// not leave unknown values, or OpenTofu rejects the result.
func NullUnknownValues(state *tfsdk.State) diag.Diagnostics {
	var diags diag.Diagnostics
	raw, err := tftypes.Transform(state.Raw, func(_ *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if !v.IsKnown() {
			return tftypes.NewValue(v.Type(), nil), nil
		}
		return v, nil
	})
	if err != nil {
		diags.AddError("Unable to Null Unknown Values", err.Error())
		return diags
	}
	state.Raw = raw
	return diags
}

// ErredOrderDetail describes an erred creation order for a warning. Unlike a
// rejected or canceled order, an erred one leaves its marketplace resource in
// Waldur in state Erred, and a partly created resource may exist behind it.
func ErredOrderDetail(orderUUID string, order *OrderDetails) string {
	msg := "no error message"
	if order != nil && order.ErrorMessage != nil && *order.ErrorMessage != "" {
		msg = *order.ErrorMessage
	}
	resource := ""
	if order != nil && order.MarketplaceResourceUuid != nil && *order.MarketplaceResourceUuid != "" {
		resource = " " + *order.MarketplaceResourceUuid
	}
	return fmt.Sprintf("Creation order %s erred: %s. Waldur keeps its marketplace resource%s in state Erred, "+
		"and a partly created resource may exist behind it; clean it up in Waldur.", orderUUID, msg, resource)
}

// IsOrderFailed reports whether an order state is final without the order having
// succeeded (erred, rejected or canceled).
func IsOrderFailed(state string) bool {
	return state == "erred" || state == "rejected" || state == "canceled"
}

// WaitForOrder blocks until a marketplace order reaches the "done" state.
func WaitForOrder(ctx context.Context, c *client.Client, orderUUID string, timeout time.Duration) (*OrderDetails, error) {
	stateConf := &retry.StateChangeConf{
		Pending: []string{"pending", "pending-consumer", "pending-provider", "pending-project", "pending-start-date", "executing", "created"},
		Target:  []string{"done"},
		Refresh: func() (interface{}, string, error) {
			var res OrderDetails
			err := c.GetURL(ctx, fmt.Sprintf("/api/marketplace-orders/%s/", orderUUID), &res)
			if err != nil {
				return nil, "", err
			}

			state := OrderState(&res)
			if IsOrderFailed(state) {
				msg := ""
				if res.ErrorMessage != nil {
					msg = *res.ErrorMessage
				}
				return &res, "failed", fmt.Errorf("order failed: %s", msg)
			}
			return &res, state, nil
		},
		Timeout:    timeout,
		Delay:      DefaultPollDelay,
		MinTimeout: DefaultPollMinTimeout,
	}

	rawResult, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}

	return rawResult.(*OrderDetails), nil
}

// ResourceWithState defines the interface for resources that have a state and error message.
type ResourceWithState interface {
	GetState() string
	GetErrorMessage() string
}

// WaitForResource blocks until a resource reaches the "OK" state.
func WaitForResource[T ResourceWithState](ctx context.Context, getResource func(context.Context) (T, error), timeout time.Duration) (T, error) {
	stateConf := &retry.StateChangeConf{
		Pending: []string{"CREATION_SCHEDULED", "CREATING", "UPDATE_SCHEDULED", "UPDATING", "DELETION_SCHEDULED", "DELETING"},
		Target:  []string{"OK"},
		Refresh: func() (interface{}, string, error) {
			res, err := getResource(ctx)
			if err != nil {
				return nil, "", err
			}

			// Use interface methods directly on res
			state := res.GetState()

			if state == "ERRED" {
				msg := res.GetErrorMessage()
				if msg == "" {
					msg = "unknown error"
				}
				return res, "failed", fmt.Errorf("%s", msg)
			}

			return res, state, nil
		},
		Timeout:    timeout,
		Delay:      DefaultPollDelay,
		MinTimeout: DefaultPollMinTimeout,
	}

	rawResult, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		var zero T
		return zero, err
	}

	return rawResult.(T), nil
}

// WaitForDeletion blocks until a resource is gone (404).
func WaitForDeletion[T ResourceWithState](ctx context.Context, getResource func(context.Context) (T, error), timeout time.Duration) error {
	stateConf := &retry.StateChangeConf{
		Pending: []string{"CREATION_SCHEDULED", "CREATING", "UPDATE_SCHEDULED", "UPDATING", "DELETION_SCHEDULED", "DELETING", "OK"},
		Refresh: func() (interface{}, string, error) {
			res, err := getResource(ctx)
			if err != nil {
				if IsNotFoundError(err) {
					return nil, "", nil
				}
				return nil, "", err
			}

			// Use interface methods
			state := res.GetState()

			if state == "ERRED" {
				msg := res.GetErrorMessage()
				if msg == "" {
					msg = "unknown error"
				}
				return res, "failed", fmt.Errorf("%s", msg)
			}

			return res, state, nil
		},
		Timeout:    timeout,
		Delay:      DefaultPollDelay,
		MinTimeout: DefaultPollMinTimeout,
	}

	_, err := stateConf.WaitForStateContext(ctx)
	return err
}
