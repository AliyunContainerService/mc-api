/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// GlobalElasticQuotaTreeSpec defines the desired state of GlobalElasticQuotaTree.
type GlobalElasticQuotaTreeSpec struct {
	Propagation bool               `json:"propagation,omitempty"`
	Tree        []ElasticQuotaSpec `json:"tree,omitempty"`
}

type ElasticQuotaSpec struct {
	Name string `json:"name,omitempty"`

	Namespaces []string `json:"namespaces,omitempty"`

	Attributes map[string]string `json:"attributes,omitempty"`

	Children []string `json:"children,omitempty"`

	Min v1.ResourceList `json:"min,omitempty"`

	Max v1.ResourceList `json:"max,omitempty"`

	StaticAssignments []StaticClusterAssignment `json:"staticAssignments,omitempty"`
}

type StaticClusterAssignment struct {
	// ClusterName is the name of the cluster the limits enforce to.
	// +required
	ClusterName string `json:"clusterName"`

	Min v1.ResourceList `json:"min,omitempty"`

	Max v1.ResourceList `json:"max,omitempty"`
}

// GlobalElasticQuotaTreeStatus defines the observed state of GlobalElasticQuotaTree.
type GlobalElasticQuotaTreeStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	Tree []ElasticQuotaStatus `json:"tree,omitempty"`
}

type ElasticQuotaStatus struct {
	Name              string                    `json:"name,omitempty"`
	Namespaces        []string                  `json:"namespaces,omitempty"`
	Children          []string                  `json:"children,omitempty"`
	Request           v1.ResourceList           `json:"request,omitempty"`
	Used              v1.ResourceList           `json:"used,omitempty"`
	StaticAssignments []ClusterAssignmentStatus `json:"staticAssignments,omitempty"`
}

type ClusterAssignmentStatus struct {
	ClusterName string          `json:"clusterName"`
	Request     v1.ResourceList `json:"request,omitempty"`
	Used        v1.ResourceList `json:"used,omitempty"`
}

// +genclient
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName={geqt,geqtree,geqtrees},scope="Cluster"

// GlobalElasticQuotaTree is the Schema for the globalelasticquotatrees API.
type GlobalElasticQuotaTree struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GlobalElasticQuotaTreeSpec   `json:"spec,omitempty"`
	Status GlobalElasticQuotaTreeStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GlobalElasticQuotaTreeList contains a list of GlobalElasticQuotaTree.
type GlobalElasticQuotaTreeList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []GlobalElasticQuotaTree `json:"items"`
}
