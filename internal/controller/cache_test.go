package controller

import (
	"testing"

	"k8s.io/apimachinery/pkg/labels"

	vtv1 "github.com/likesavabutworse/vttestserver-operator/api/v1alpha1"
)

// The controllers read server pods, snapshot Jobs and snapshot Job pods from the cache. If one of them
// lost the label that the cache filters on, the controller would no longer see it.
func TestCacheSelectsTheObjectsTheOperatorMakes(t *testing.T) {
	server := &vtv1.VTTestServer{}
	server.Name = "shop"
	snap := &vtv1.VTTestServerSnapshot{}
	snap.Name = "nightly"
	other := labels.Set{"app": "web"}

	byObject := CacheOptions(nil).ByObject
	if len(byObject) != 2 {
		t.Fatalf("want a filter for Pods and Jobs, got %d entries", len(byObject))
	}
	for obj, c := range byObject {
		for name, set := range map[string]labels.Set{"server pod": labelsFor(server), "snapshot Job or pod": jobLabels(snap)} {
			if !c.Label.Matches(set) {
				t.Errorf("%T cache must select a %s", obj, name)
			}
		}
		if c.Label.Matches(other) {
			t.Errorf("%T cache must not select an unrelated object", obj)
		}
	}
}
