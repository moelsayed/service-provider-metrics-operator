package flux

import (
	"testing"

	helmv2 "github.com/fluxcd/helm-controller/api/v2"
	"github.com/fluxcd/pkg/apis/meta"
	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	apiv1alpha1 "github.com/openmcp-project/service-provider-metrics-operator/api/v1alpha1"
)

func TestFluxStatus(t *testing.T) {
	tests := []struct {
		name       string
		generation int64
		conditions []metav1.Condition
		want       apiv1alpha1.InstancePhase
	}{
		{
			name: "no conditions",
			want: apiv1alpha1.Pending,
		},
		{
			name:       "ready",
			conditions: []metav1.Condition{{Type: meta.ReadyCondition, Status: metav1.ConditionTrue}},
			want:       apiv1alpha1.Ready,
		},
		{
			name:       "not ready",
			conditions: []metav1.Condition{{Type: meta.ReadyCondition, Status: metav1.ConditionFalse}},
			want:       apiv1alpha1.Pending,
		},
		{
			name:       "ready for an older generation",
			generation: 2,
			conditions: []metav1.Condition{{Type: meta.ReadyCondition, Status: metav1.ConditionTrue, ObservedGeneration: 1}},
			want:       apiv1alpha1.Pending,
		},
		{
			name: "stalled",
			conditions: []metav1.Condition{
				{Type: meta.ReadyCondition, Status: metav1.ConditionFalse},
				{Type: meta.StalledCondition, Status: metav1.ConditionTrue},
			},
			want: apiv1alpha1.Failed,
		},
		{
			name:       "stalled for an older generation",
			generation: 2,
			conditions: []metav1.Condition{
				{Type: meta.ReadyCondition, Status: metav1.ConditionFalse, ObservedGeneration: 1},
				{Type: meta.StalledCondition, Status: metav1.ConditionTrue, ObservedGeneration: 1},
			},
			want: apiv1alpha1.Pending,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hr := &helmv2.HelmRelease{
				ObjectMeta: metav1.ObjectMeta{Name: HelmReleaseName, Generation: tt.generation},
				Status:     helmv2.HelmReleaseStatus{Conditions: tt.conditions},
			}
			status := FluxStatus(hr, apiv1alpha1.PlatformCluster)
			assert.Equal(t, tt.want, status.Phase)
			assert.Equal(t, apiv1alpha1.PlatformCluster, status.Location)
		})
	}
}
