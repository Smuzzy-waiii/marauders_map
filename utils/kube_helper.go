package utils

import (
	"fmt"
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

func newKubeConn(kubeApiPath string) (*kubernetes.Clientset, error) {
	config := &rest.Config{
		Host:            kubeApiPath,
		TLSClientConfig: rest.TLSClientConfig{Insecure: true}, // Uncomment if using HTTP
	}
	client, err := kubernetes.NewForConfig(config)
	return client, err
}

func DoesNamespaceExist(c *gin.Context, namespace string, kubeApiPath string) (bool, error) {
	conn, err := newKubeConn(kubeApiPath)
	if err != nil {
		return false, err
	}
	pns, err := conn.CoreV1().Namespaces().Get(c, namespace, metav1.GetOptions{})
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

func DoesPodExistInNamespace(c *gin.Context, ns string, podname string, kubeApiPath string) (bool, error) {
	conn, err := newKubeConn(kubeApiPath)
	if err != nil {
		return false, err
	}
	pod, err := conn.CoreV1().Pods(ns).Get(c, podname, metav1.GetOptions{})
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

func DoesDeploymentExistInNamespace(c *gin.Context, ns string, deploymentName string, kubeApiPath string) (bool, error) {
	conn, err := newKubeConn(kubeApiPath)
	if err != nil {
		return false, err
	}
	deployment, err := conn.AppsV1().Deployments(ns).Get(c, deploymentName, metav1.GetOptions{})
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

func DoReplicasExist(c *gin.Context, ns string, podname string, kubeApiPath string) (bool, error) {
	conn, err := newKubeConn(kubeApiPath)
	if err != nil {
		return false, err
	}
	replicaSets, err := conn.AppsV1().ReplicaSets(ns).List(c, metav1.ListOptions{})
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

func CheckRevisionNum(c *gin.Context, ns string, podname string, kubeApiPath string) (bool, error) {
	conn, err := newKubeConn(kubeApiPath)
	if err != nil {
		return false, err
	}
	replicaSets, err := conn.AppsV1().ReplicaSets(ns).List(c, metav1.ListOptions{})
	if err != nil {
		return false, err
	}
	fmt.Print(replicaSets)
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
