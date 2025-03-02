package utils

import (
	"fmt"
	v1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func KubeNameSpacefromSRN(srn string) string {
	return srn
}

func NewKubeConn(kubeApiPath string) (*kubernetes.Clientset, error) {
	config := &rest.Config{
		Host:            kubeApiPath,
		TLSClientConfig: rest.TLSClientConfig{Insecure: true}, // Uncomment if using HTTP
	}
	client, err := kubernetes.NewForConfig(config)
	return client, err
}

func DoesNamespaceExist(c *gin.Context, client *kubernetes.Clientset, namespace string) (bool, error) {
	pns, err := client.CoreV1().Namespaces().Get(c, namespace, metav1.GetOptions{})
	if err != nil {
		err_, ok := err.(*errors.StatusError)
		if ok && err_.ErrStatus.Reason == "NotFound" {
			return false, nil
		}
		return false, err
	}
	if pns != nil {
		return true, nil
	}
	return false, nil
}

func DoesPodExistInNamespace(c *gin.Context, client *kubernetes.Clientset, ns string, podname string) (bool, error) {
	pod, err := client.CoreV1().Pods(ns).Get(c, podname, metav1.GetOptions{})
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return false, nil
		}
		return false, err
	}
	if pod != nil {
		return true, nil
	}
	return false, nil
}

func DoesDeploymentExistInNamespace(c *gin.Context, client *kubernetes.Clientset, ns string, deploymentName string) (bool, error) {
	deployment, err := client.AppsV1().Deployments(ns).Get(c, deploymentName, metav1.GetOptions{})
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return false, nil
		}
		return false, err
	}
	if deployment != nil {
		return true, nil
	}
	return false, nil
}

func DoesServiceExistInNamespace(c *gin.Context, client *kubernetes.Clientset, ns string, serviceName string) (bool, error) {
	service, err := GetServiceInNamespace(c, client, ns, serviceName)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return false, nil
		}
		return false, err
	}
	if service != nil {
		return true, nil
	}
	return false, nil
}

func GetDeploymentInNamespace(c *gin.Context, client *kubernetes.Clientset, ns string, deploymentName string) (*v1.Deployment, error) {
	deployment, err := client.AppsV1().Deployments(ns).Get(c, deploymentName, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return deployment, nil
}

func GetPodInNamespace(c *gin.Context, client *kubernetes.Clientset, ns string, podName string) (*corev1.Pod, error) {
	pod, err := client.CoreV1().Pods(ns).Get(c, podName, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return pod, nil
}

func GetServiceInNamespace(c *gin.Context, client *kubernetes.Clientset, namespace string, serviceName string) (*corev1.Service, error) {
	service, err := client.CoreV1().Services(namespace).Get(c, serviceName, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return service, nil
}

func GetPodsFromDeployment(c *gin.Context, client *kubernetes.Clientset, deployment *v1.Deployment) (*corev1.PodList, error) {
	ns := deployment.GetNamespace()
	labelSelector := labels.Set(deployment.Spec.Selector.MatchLabels).AsSelector().String()

	// Get the list of pods that match the deployment selector
	pods, err := client.CoreV1().Pods(ns).List(c, metav1.ListOptions{
		LabelSelector: labelSelector,
	})
	if err != nil {
		return nil, err
	}

	return pods, nil
}

func GetReplicaSetsForDeployment(c *gin.Context, client *kubernetes.Clientset, deployment *v1.Deployment) ([]v1.ReplicaSet, error) {
	namespace := deployment.Namespace
	labelSelector := labels.Set(deployment.Spec.Selector.MatchLabels).AsSelector().String()

	// Get the list of ReplicaSets that match the deployment selector
	replicaSets, err := client.AppsV1().ReplicaSets(namespace).List(c, metav1.ListOptions{
		LabelSelector: labelSelector,
	})
	if err != nil {
		return nil, err
	}

	// Filter ReplicaSets that are owned by this Deployment
	var ownedReplicaSets []v1.ReplicaSet
	for _, rs := range replicaSets.Items {
		for _, ownerRef := range rs.OwnerReferences {
			if ownerRef.Kind == "Deployment" && ownerRef.Name == deployment.Name {
				ownedReplicaSets = append(ownedReplicaSets, rs)
			}
		}
	}

	return ownedReplicaSets, nil
}

func DoReplicasExist(c *gin.Context, client *kubernetes.Clientset, ns string, podname string) (bool, error) {
	replicaSets, err := client.AppsV1().ReplicaSets(ns).List(c, metav1.ListOptions{})
	if err != nil {
		return false, err
	}
	for _, rs := range replicaSets.Items {
		fmt.Print(rs)
		// Check if the ReplicaSet name contains our podname prefix
		if strings.Contains(rs.Name, podname) {
			// Check if the ReplicaSet has exactly 3 replicas (based on your condition)
			if rs.Status.ReadyReplicas == 3 {
				return true, nil
			}
		}
	}
	return false, nil
}

func CheckRevisionNum(c *gin.Context, client *kubernetes.Clientset, ns string, podname string) (bool, error) {
	replicaSets, err := client.AppsV1().ReplicaSets(ns).List(c, metav1.ListOptions{})
	if err != nil {
		return false, err
	}
	for _, rs := range replicaSets.Items {
		// Check if the ReplicaSet name contains our podname prefix
		if strings.Contains(rs.Name, podname) {
			// Extract the revision number from annotations
			revisionStr, exists := rs.Annotations["deployment.kubernetes.io/revision"]
			if !exists {
				continue
			}

			// Convert revision string to int
			revision, err := strconv.Atoi(revisionStr)
			if err != nil {
				continue
			}

			// Check if revision is greater than 3
			if revision > 1 {
				return true, nil
			}
		}
	}
	return false, nil
}
