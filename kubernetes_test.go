package preview

import "testing"

func TestIsRolloutComplete(t *testing.T) {
	tests := []struct {
		name   string
		status RolloutStatus
		want   bool
	}{
		{
			name:   "single replica available",
			status: RolloutStatus{DesiredReplicas: 1, UpdatedReplicas: 1, AvailableReplicas: 1, TotalReplicas: 1},
			want:   true,
		},
		{
			name:   "all five replicas updated and available",
			status: RolloutStatus{DesiredReplicas: 5, UpdatedReplicas: 5, AvailableReplicas: 5, TotalReplicas: 5},
			want:   true,
		},
		{
			name:   "old replicas still serving",
			status: RolloutStatus{DesiredReplicas: 5, UpdatedReplicas: 3, AvailableReplicas: 5, TotalReplicas: 5},
			want:   false,
		},
		{
			name:   "one updated replica still starting",
			status: RolloutStatus{DesiredReplicas: 5, UpdatedReplicas: 5, AvailableReplicas: 4, TotalReplicas: 5},
			want:   false,
		},
		{
			// Four new pods and one old pod are available while the fifth new pod starts.
			name:   "old replica masks an unavailable replacement",
			status: RolloutStatus{DesiredReplicas: 5, UpdatedReplicas: 5, AvailableReplicas: 5, TotalReplicas: 6},
			want:   false,
		},
		{
			name:   "scaled to zero",
			status: RolloutStatus{},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRolloutComplete(tt.status); got != tt.want {
				t.Errorf("isRolloutComplete(%+v) = %t, want %t", tt.status, got, tt.want)
			}
		})
	}
}
