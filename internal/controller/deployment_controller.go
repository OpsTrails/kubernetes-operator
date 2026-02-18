// Package controller implements the Kubernetes controller that watches Deployments
// for the opstrails.dev/track annotation and creates events on rollout completion.
package controller

import (
	"context"
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/opstrails/kubernetes-operator/internal/client"
)

const (
	annotationTrack   = "opstrails.dev/track"
	annotationSubject = "opstrails.dev/subject"
	annotationSource  = "opstrails.dev/source"
	annotationType    = "opstrails.dev/type"
)

// DeploymentReconciler watches Deployments and creates OpsTrails events.
type DeploymentReconciler struct {
	ctrlclient.Client
	Scheme    *runtime.Scheme
	OpsTrails *client.Client
}

// Reconcile handles Deployment changes.
func (r *DeploymentReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var deployment appsv1.Deployment
	if err := r.Get(ctx, req.NamespacedName, &deployment); err != nil {
		return ctrl.Result{}, ctrlclient.IgnoreNotFound(err)
	}

	// Only track annotated deployments
	annotations := deployment.GetAnnotations()
	if annotations[annotationTrack] != "true" {
		return ctrl.Result{}, nil
	}

	// Only fire when rollout is complete
	if deployment.Status.ReadyReplicas != *deployment.Spec.Replicas {
		return ctrl.Result{}, nil
	}
	if deployment.Status.UpdatedReplicas != *deployment.Spec.Replicas {
		return ctrl.Result{}, nil
	}

	// Extract container image version
	version := ""
	if len(deployment.Spec.Template.Spec.Containers) > 0 {
		image := deployment.Spec.Template.Spec.Containers[0].Image
		if idx := strings.LastIndex(image, ":"); idx != -1 {
			version = image[idx+1:]
		}
	}

	// Build event
	subject := annotations[annotationSubject]
	if subject == "" {
		subject = deployment.Namespace
	}

	source := annotations[annotationSource]
	if source == "" {
		source = fmt.Sprintf("//k8s/%s/%s", deployment.Namespace, deployment.Name)
	}

	eventType := annotations[annotationType]
	if eventType == "" {
		eventType = "deployment"
	}

	event := client.Event{
		Type:    eventType,
		Source:  source,
		Subject: subject,
		Version: version,
		Data: map[string]interface{}{
			"namespace":  deployment.Namespace,
			"deployment": deployment.Name,
			"replicas":   *deployment.Spec.Replicas,
		},
	}

	resp, err := r.OpsTrails.TrackEvent(ctx, event)
	if err != nil {
		logger.Error(err, "Failed to track event", "deployment", req.NamespacedName)
		return ctrl.Result{}, err
	}

	logger.Info("Event tracked", "eventId", resp.ID, "deployment", req.NamespacedName)
	return ctrl.Result{}, nil
}

// SetupWithManager registers the controller with the manager.
func (r *DeploymentReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1.Deployment{}).
		Complete(r)
}
