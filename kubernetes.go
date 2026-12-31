package preview

// RolloutStatus holds replica counts for one Deployment at a point in time.
type RolloutStatus struct {
	AvailableReplicas int32
	UpdatedReplicas   int32
	DesiredReplicas   int32
	TotalReplicas     int32
}

// isRolloutComplete checks replica counts only. A preview must have at least
// one replica, even if scaling to zero was intentional.
func isRolloutComplete(status RolloutStatus) bool {
	return status.DesiredReplicas > 0 &&
		status.UpdatedReplicas == status.DesiredReplicas &&
		status.AvailableReplicas == status.DesiredReplicas &&
		status.TotalReplicas == status.DesiredReplicas
}
