package v1

import (
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type WebsiteSpec struct {
    URL string `json:"url"`
}

type WebsiteStatus struct {
    PodName string `json:"podName,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
type Website struct {
    metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitempty"`

    Spec   WebsiteSpec   `json:"spec,omitempty"`
    Status WebsiteStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type WebsiteList struct {
    metav1.TypeMeta `json:",inline"`
    metav1.ListMeta `json:"metadata,omitempty"`
    Items           []Website `json:"items"`
}

func init() {
    SchemeBuilder.Register(&Website{}, &WebsiteList{})
}
