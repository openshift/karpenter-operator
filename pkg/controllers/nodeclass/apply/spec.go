package nodeclassapply

import (
	"fmt"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"

	"sigs.k8s.io/controller-runtime/pkg/client"
)

// SpecObject builds an apply payload without the live object's metadata, defaults, or status.
func SpecObject(cl client.Client, obj client.Object, spec any) (*unstructured.Unstructured, error) {
	gvk, err := cl.GroupVersionKindFor(obj)
	if err != nil {
		return nil, err
	}
	fields, err := runtime.DefaultUnstructuredConverter.ToUnstructured(spec)
	if err != nil {
		return nil, fmt.Errorf("converting %s spec: %w", gvk.Kind, err)
	}
	u := &unstructured.Unstructured{Object: map[string]any{"spec": fields}}
	u.SetGroupVersionKind(gvk)
	u.SetName(obj.GetName())
	return u, nil
}
