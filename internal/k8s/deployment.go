package k8s

import (
	"context"
	"fmt"
	"github.com/pmdroid/clickjitsu/internal/config"

	"github.com/pmdroid/clickjitsu/pkg/models"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *Client) CreateDeployment(ctx context.Context, session *models.Session, cfg *config.Config) (*appsv1.Deployment, error) {
	deploymentName := fmt.Sprintf("browser-session-%s", session.ID)
	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      deploymentName,
			Namespace: session.Namespace,
			Labels: map[string]string{
				"app": deploymentName,
			},
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: int32Ptr(1),
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app": deploymentName,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"app": deploymentName,
					},
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "browser",
							Image: cfg.BrowserImage,
							Ports: []corev1.ContainerPort{
								{
									Name:          "http",
									ContainerPort: 8080,
									Protocol:      corev1.ProtocolTCP,
								},
							},
							Env: []corev1.EnvVar{
								{
									Name:  "NEKO_WEBRTC_ICELITE",
									Value: "false",
								},
								{
									Name:  "NEKO_SERVER_PROXY",
									Value: "true",
								},
								{
									Name:  "NEKO_WEBRTC_ICESERVERS_FRONTEND",
									Value: cfg.IceServers,
								},
								{
									Name:  "NEKO_WEBRTC_ICESERVERS_BACKEND",
									Value: cfg.IceServers,
								},
							},
							Resources: corev1.ResourceRequirements{
								Requests: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse("500m"),
									corev1.ResourceMemory: resource.MustParse("1Gi"),
								},
								Limits: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse("2"),
									corev1.ResourceMemory: resource.MustParse("4Gi"),
								},
							},
							SecurityContext: &corev1.SecurityContext{
								Capabilities: &corev1.Capabilities{
									Add: []corev1.Capability{"SYS_ADMIN"},
								},
							},
						},
						{
							Name:  "runner",
							Image: cfg.RunnerImage,
							Command: []string{
								"python",
								"-c",
								`
import asyncio
import os
import requests
from browser_use import Agent, BrowserSession
from browser_use.llm import ChatOpenAI

browser_session = BrowserSession(cdp_url=os.environ["CDP_SERVICE_URL"], stealth=True)

async def main():
    agent = Agent(
        task=os.environ["PROMPT"],
        llm=ChatOpenAI(model="o4-mini", temperature=1.0),
        browser_session=browser_session,
    )
    history = await agent.run()
    result = history.final_result()
    requests.patch(url=os.environ["APP_URL"] + "/api/v1/sessions/" + os.environ["SESSION_ID"], json={ "result": result })

asyncio.run(main())
`,
							},
							Env: []corev1.EnvVar{
								{
									Name:  "CDP_SERVICE_URL",
									Value: "http://localhost:9222",
								},
								{
									Name:  "APP_URL",
									Value: cfg.ClickjitsuServiceUrl,
								},
								{
									Name:  "PROMPT",
									Value: session.Prompt,
								},
								{
									Name:  "SESSION_ID",
									Value: session.ID,
								},
								{
									Name:  "PYTHONUNBUFFERED",
									Value: "1",
								},
								{
									Name:  "BROWSER_USE_CONFIG_DIR",
									Value: "/tmp",
								},
								{
									Name:  "OPENAI_API_KEY",
									Value: cfg.OpenAIAPIKey,
								},
							},
							Resources: corev1.ResourceRequirements{
								Requests: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse("100m"),
									corev1.ResourceMemory: resource.MustParse("256Mi"),
								},
								Limits: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse("500m"),
									corev1.ResourceMemory: resource.MustParse("1Gi"),
								},
							},
						},
					},
					RestartPolicy: corev1.RestartPolicyAlways,
				},
			},
		},
	}

	return c.clientset.AppsV1().Deployments(deployment.Namespace).Create(ctx, deployment, metav1.CreateOptions{})
}
