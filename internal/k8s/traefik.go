package k8s

import (
	"context"
	"fmt"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
)

var (
	IngressRouteGVR = schema.GroupVersionResource{
		Group:    "traefik.io",
		Version:  "v1alpha1",
		Resource: "ingressroutes",
	}
)

func (c *Client) CreateIngressRoute(ctx context.Context, deployment *appsv1.Deployment, sessionId, domain string) (string, error) {
	dynamicClient := c.getDynamicClient()
	if dynamicClient == nil {
		return "", fmt.Errorf("failed to initialize dynamic client")
	}

	externalUrl := fmt.Sprintf("%s.%s", sessionId, domain)
	ingressRoute := map[string]interface{}{
		"apiVersion": "traefik.io/v1alpha1",
		"kind":       "IngressRoute",
		"metadata": map[string]interface{}{
			"name":      deployment.Name,
			"namespace": deployment.Namespace,
		},
		"spec": map[string]interface{}{
			"entryPoints": []string{"web"},
			"routes": []map[string]interface{}{
				{
					"match": fmt.Sprintf("Host(`%s`)", externalUrl),
					"kind":  "Rule",
					"services": []map[string]interface{}{
						{
							"name": deployment.Name,
							"port": 8080,
						},
					},
				},
			},
		},
	}

	ingressRouteObj := &unstructured.Unstructured{Object: ingressRoute}
	_, err := dynamicClient.
		Resource(IngressRouteGVR).
		Namespace(deployment.Namespace).
		Create(ctx, ingressRouteObj, metav1.CreateOptions{})

	if err != nil {
		return "", fmt.Errorf("failed to create ingress route: %w", err)
	}

	return fmt.Sprintf("https://%s?usr=neko&pwd=neko&embed=1&volume=1", externalUrl), nil
}

func (c *Client) getDynamicClient() dynamic.Interface {
	return c.dynamicClient
}
