// Package main is the entry point for the OpsTrails Kubernetes operator.
package main

import (
	"flag"
	"os"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	"github.com/opstrails/kubernetes-operator/internal/client"
	"github.com/opstrails/kubernetes-operator/internal/controller"
)

var scheme = runtime.NewScheme()

func init() {
	utilruntime.Must(appsv1.AddToScheme(scheme))
}

func main() {
	var apiKey string
	var apiURL string
	var metricsAddr string

	flag.StringVar(&apiKey, "api-key", os.Getenv("OPSTRAILS_API_KEY"), "OpsTrails API key")
	flag.StringVar(&apiURL, "api-url", os.Getenv("OPSTRAILS_API_URL"), "OpsTrails API URL")
	flag.StringVar(&metricsAddr, "metrics-bind-address", ":8080", "Metrics bind address")
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseDevMode(true)))
	logger := ctrl.Log.WithName("setup")

	if apiKey == "" {
		logger.Error(nil, "API key is required (--api-key or OPSTRAILS_API_KEY)")
		os.Exit(1)
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:         scheme,
		LeaderElection: false,
	})
	if err != nil {
		logger.Error(err, "Unable to create manager")
		os.Exit(1)
	}

	opsClient := client.New(apiKey, apiURL)

	if err := (&controller.DeploymentReconciler{
		Client:    mgr.GetClient(),
		Scheme:    mgr.GetScheme(),
		OpsTrails: opsClient,
	}).SetupWithManager(mgr); err != nil {
		logger.Error(err, "Unable to create controller")
		os.Exit(1)
	}

	logger.Info("Starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		logger.Error(err, "Problem running manager")
		os.Exit(1)
	}
}
