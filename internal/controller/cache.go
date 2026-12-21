package controller

import (
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// CacheOptions limits the cache of Pods and Jobs to the ones that the operator made: the server pods
// and the pods and Jobs of snapshots all carry the managed-by label. Without it the operator would
// keep every Pod and Job of the cluster in memory. ConfigMaps stay unfiltered, because users create
// the VSchema and SQL ConfigMaps that servers point to. They are watched as metadata only (see
// SetupWithManager) and ClientOptions makes the client read their data from the API server.
func CacheOptions(namespaces map[string]cache.Config) cache.Options {
	managed := cache.ByObject{Label: labels.SelectorFromSet(labels.Set{labelManaged: managedBy})}
	return cache.Options{
		DefaultNamespaces: namespaces,
		ByObject:          map[client.Object]cache.ByObject{&corev1.Pod{}: managed, &batchv1.Job{}: managed},
	}
}

// ClientOptions makes the manager client read ConfigMaps from the API server, not from the cache.
// The controllers watch ConfigMaps as metadata only, so the cache never holds their data.
func ClientOptions() client.Options {
	return client.Options{Cache: &client.CacheOptions{DisableFor: []client.Object{&corev1.ConfigMap{}}}}
}
