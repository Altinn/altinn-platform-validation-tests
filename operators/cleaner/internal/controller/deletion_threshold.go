package controller

import "time"

/*
TODO: It might make sense to have more granular thresholds for the various tests.
Haven't really had the time to work on this so this should work for now.
As we add more and more tests, we might need to be a bit more aggressive with cleanups tho.
*/
var (
	DeletionThreshold               = 15 * time.Minute
	SupportingPodsDeletionThreshold = 5 * time.Minute // -initializer and -starter from the k6 operator
	// NotFinishedRequeueInterval is how long a reconciler waits before it
	// looks again at a Job, Pod or TestRun that is older than
	// DeletionThreshold but has not finished: one that is waiting to be
	// scheduled or still running. Those are never deleted. A change to their
	// status triggers a reconcile too, so this only makes sure they are not
	// forgotten.
	NotFinishedRequeueInterval = 5 * time.Minute
	// StuckTestRunThreshold is how old a TestRun the k6 operator has not
	// started may get before it is deleted: it no longer waits for a
	// slot, it is stuck.
	StuckTestRunThreshold = time.Hour
	// MaxTestRunAge is how old a TestRun that has not ended may get before
	// it is deleted, whatever its stage. No test runs this long: the k6
	// operator left some in stage started for more than 100 days after
	// their runners were gone.
	MaxTestRunAge = 24 * time.Hour
)
