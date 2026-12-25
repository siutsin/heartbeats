package heartbeats

import ctrl "sigs.k8s.io/controller-runtime"

// resultForProbe returns the reconcile result after a probe.
func resultForProbe(probeErr error) (ctrl.Result, error) {
	if probeErr != nil {
		return ctrl.Result{}, nil
	}
	return ctrl.Result{}, nil
}
