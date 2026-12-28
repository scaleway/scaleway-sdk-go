package lb

import (
	"errors"
	"testing"
	"time"
)

func TestWaitForLbInstances(t *testing.T) {
	interval := time.Millisecond
	calls := 0
	_, err := waitForLbInstances(nil, &interval, func() (*LB, error) {
		calls++
		switch calls {
		case 1:
			return &LB{Status: LBStatusPending}, nil
		case 2:
			return &LB{Status: LBStatusReady, Instances: []*Instance{
				{Status: InstanceStatusReady}, {Status: InstanceStatusPending},
			}}, nil
		default:
			return &LB{Status: LBStatusReady, Instances: []*Instance{{Status: InstanceStatusReady}}}, nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatalf("expected 3 polls, got %d", calls)
	}
}

func TestWaitForPNLbError(t *testing.T) {
	listErr := errors.New("permission denied")
	_, err := waitForPNLb(nil, nil, func() ([]*PrivateNetwork, error) {
		return nil, listErr
	})
	if !errors.Is(err, listErr) {
		t.Fatalf("expected list error, got %v", err)
	}
}

func TestWaitForEmptyLists(t *testing.T) {
	_, err := waitForLbInstances(nil, nil, func() (*LB, error) {
		return &LB{Status: LBStatusReady}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = waitForPNLb(nil, nil, func() ([]*PrivateNetwork, error) {
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
