package controllers

import (
    "context"
    "fmt"

    corev1 "k8s.io/api/core/v1"
    "k8s.io/apimachinery/pkg/api/errors"
    "k8s.io/apimachinery/pkg/runtime"
    "k8s.io/apimachinery/pkg/types"
    "k8s.io/apimachinery/pkg/util/intstr"
    ctrl "sigs.k8s.io/controller-runtime"
    "sigs.k8s.io/controller-runtime/pkg/client"
    "sigs.k8s.io/controller-runtime/pkg/log"

    webv1 "github.com/ton_user/website-operator/api/v1"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/apimachinery/pkg/runtime/schema"
)

type WebsiteReconciler struct {
    client.Client
    Scheme *runtime.Scheme
}

func (r *WebsiteReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    logger := log.FromContext(ctx)

    var website webv1.Website
    if err := r.Get(ctx, req.NamespacedName, &website); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    podName := fmt.Sprintf("website-%s", website.Name)

    var existingPod corev1.Pod
    err := r.Get(ctx, types.NamespacedName{Name: podName, Namespace: website.Namespace}, &existingPod)
    if err != nil && errors.IsNotFound(err) {
        pod := corev1.Pod{
            ObjectMeta: metav1.ObjectMeta{
                Name:      podName,
                Namespace: website.Namespace,
                Labels: map[string]string{
                    "app": "website",
                },
                OwnerReferences: []metav1.OwnerReference{
                    *metav1.NewControllerRef(&website, schema.GroupVersionKind{
                        Group:   webv1.GroupVersion.Group,
                        Version: webv1.GroupVersion.Version,
                        Kind:    "Website",
                    }),
                },
            },
            Spec: corev1.PodSpec{
                Containers: []corev1.Container{
                    {
                        Name:  "nginx",
                        Image: "nginx:alpine",
                        Ports: []corev1.ContainerPort{
                            {ContainerPort: 80, Protocol: corev1.ProtocolTCP},
                        },
                        ReadinessProbe: &corev1.Probe{
                            Handler: corev1.Handler{
                                HTTPGet: &corev1.HTTPGetAction{
                                    Path: "/",
                                    Port: intstr.FromInt(80),
                                },
                            },
                            InitialDelaySeconds: 5,
                            PeriodSeconds:       10,
                        },
                    },
                },
            },
        }

        if err := r.Create(ctx, &pod); err != nil {
            logger.Error(err, "Failed to create Pod")
            return ctrl.Result{}, err
        }

        website.Status.PodName = pod.Name
        if err := r.Status().Update(ctx, &website); err != nil {
            logger.Error(err, "Failed to update Website status")
            return ctrl.Result{}, err
        }

        logger.Info("Created Pod for Website", "pod", pod.Name)
    }

    return ctrl.Result{}, nil
}

func (r *WebsiteReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&webv1.Website{}).
        Owns(&corev1.Pod{}).
        Complete(r)
}
