package k8s

import (
	"context"
	"fmt"

	"github.com/pmdroid/clickjitsu/internal/config"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Client struct {
	clientset     *kubernetes.Clientset
	dynamicClient dynamic.Interface
	restConfig    *rest.Config
	config        *config.Config
}

func NewClient(cfg *config.Config) (*Client, error) {
	var k8sConfig *rest.Config
	var err error

	if cfg.KubeConfig != "" {
		k8sConfig, err = clientcmd.BuildConfigFromFlags("", cfg.KubeConfig)
	} else {
		k8sConfig, err = rest.InClusterConfig()
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes config: %w", err)
	}

	clientset, err := kubernetes.NewForConfig(k8sConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	dynamicClient, err := dynamic.NewForConfig(k8sConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create dynamic client: %w", err)
	}

	return &Client{
		clientset:     clientset,
		dynamicClient: dynamicClient,
		restConfig:    k8sConfig,
		config:        cfg,
	}, nil
}

func (c *Client) CreateNamespace(ctx context.Context, name string) error {
	namespace := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
		},
	}

	_, err := c.clientset.
		CoreV1().
		Namespaces().
		Create(ctx, namespace, metav1.CreateOptions{})

	return err
}

func (c *Client) DeleteNamespace(ctx context.Context, name string) error {
	return c.clientset.
		CoreV1().
		Namespaces().
		Delete(ctx, name, metav1.DeleteOptions{})
}

func (c *Client) CreateService(ctx context.Context, deployment *appsv1.Deployment) error {
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      deployment.Name,
			Namespace: deployment.Namespace,
			Labels: map[string]string{
				"app": deployment.Name,
			},
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{
				"app": deployment.Name,
			},
			Ports: []corev1.ServicePort{
				{
					Name:     "http",
					Port:     *int32Ptr(8080),
					Protocol: corev1.ProtocolTCP,
				},
				{
					Name:     "cdp",
					Port:     *int32Ptr(9222),
					Protocol: corev1.ProtocolTCP,
				},
			},
			Type: corev1.ServiceTypeClusterIP,
		},
	}

	_, err := c.clientset.
		CoreV1().
		Services(deployment.Namespace).
		Create(ctx, service, metav1.CreateOptions{})

	return err
}

func (c *Client) ListPod(ctx context.Context, namespace, sessionId string) (*corev1.PodList, error) {
	pod, err := c.clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("app=browser-session-%s", sessionId),
	})
	if err != nil {
		return nil, err
	}

	return pod, nil
}

func (c *Client) GetDeployment(ctx context.Context, namespace, name string) (*appsv1.Deployment, error) {
	deployment, err := c.clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return deployment, nil
}
