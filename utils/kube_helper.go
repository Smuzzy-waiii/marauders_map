package utils

import (
	"github.com/gin-gonic/gin"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"strings"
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
