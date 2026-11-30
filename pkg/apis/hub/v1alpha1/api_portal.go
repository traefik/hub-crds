/*
Copyright (C) 2022-2026 Traefik Labs

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published
by the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// APIPortal defines a developer portal for accessing the documentation of APIs.
// +kubebuilder:subresource:status
type APIPortal struct {
	metav1.TypeMeta `json:",inline"`
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// The desired behavior of this APIPortal.
	Spec APIPortalSpec `json:"spec,omitempty"`

	// The current status of this APIPortal.
	// +optional
	Status APIPortalStatus `json:"status,omitempty"`
}

// APIPortalSpec configures an APIPortal.
type APIPortalSpec struct {
	// Title is the public facing name of the APIPortal.
	// +optional
	Title string `json:"title,omitempty"`

	// Description of the APIPortal.
	// +optional
	Description string `json:"description,omitempty"`

	// TrustedURLs are the urls that are trusted by the OAuth 2.0 authorization server.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=1
	// +kubebuilder:validation:XValidation:message="must be a valid URLs",rule="self.all(x, isURL(x))"
	TrustedURLs []string `json:"trustedUrls"`

	// UI holds the UI customization options.
	// +optional
	UI *UISpec `json:"ui,omitempty"`

	// Auth references the APIPortalAuth resource for authentication configuration.
	// +optional
	Auth *APIPortalAuthReference `json:"auth,omitempty"`

	// AllowedAPICatalogItems limits the APICatalogItems that can attach to this APIPortal.
	// If not set, only the APICatalogItems of the namespace of this APIPortal can attach to it.
	// +optional
	AllowedAPICatalogItems *AllowedAPICatalogItems `json:"allowedApiCatalogItems,omitempty"`
}

// AllowedAPICatalogItems defines which APICatalogItems can attach to an APIPortal.
type AllowedAPICatalogItems struct {
	// Namespaces indicates the namespaces from which APICatalogItems can attach to this APIPortal.
	Namespaces APICatalogItemNamespaces `json:"namespaces"`
}

// APICatalogItemNamespaces indicates the namespaces from which APICatalogItems can attach to an APIPortal.
// +kubebuilder:validation:XValidation:message="selector or names is required when from is Selector",rule="!(has(self.from) && self.from == 'Selector') || has(self.selector) || has(self.names)"
// +kubebuilder:validation:XValidation:message="selector and names can only be set when from is Selector",rule="(has(self.from) && self.from == 'Selector') || (!has(self.selector) && !has(self.names))"
type APICatalogItemNamespaces struct {
	// From indicates where this APIPortal selects APICatalogItems. Possible values are:
	//
	// * All: APICatalogItems in all namespaces can attach to this APIPortal.
	// * Selector: APICatalogItems in the namespaces that Selector matches, or that Names lists,
	//   can attach to this APIPortal.
	// * Same: only APICatalogItems in the namespace of this APIPortal can attach to it.
	//
	// An empty From means "Same".
	// +optional
	// +kubebuilder:default=Same
	// +kubebuilder:validation:Enum=All;Selector;Same
	From FromNamespaces `json:"from,omitempty"`

	// Selector matches the namespaces from which APICatalogItems can attach to this APIPortal.
	// Setting this field requires From to be "Selector".
	// An empty Selector matches all the namespaces.
	// An unset Selector matches no namespace, so Names must then list at least one.
	// +optional
	Selector *metav1.LabelSelector `json:"selector,omitempty"`

	// Names lists the namespaces from which APICatalogItems can attach to this APIPortal.
	// Setting this field requires From to be "Selector".
	// These namespaces come in addition to the namespaces that Selector matches.
	// Each name must be unique.
	// +optional
	// +listType=set
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=100
	// +kubebuilder:validation:items:MaxLength=63
	Names []string `json:"names,omitempty"`
}

// FromNamespaces specifies the namespaces from which APICatalogItems can attach to an APIPortal.
type FromNamespaces string

const (
	// NamespacesFromAll lets APICatalogItems in all namespaces attach to the APIPortal.
	NamespacesFromAll FromNamespaces = "All"
	// NamespacesFromSelector lets APICatalogItems in the selected namespaces attach to the APIPortal.
	NamespacesFromSelector FromNamespaces = "Selector"
	// NamespacesFromSame lets only APICatalogItems in the namespace of the APIPortal attach to it.
	NamespacesFromSame FromNamespaces = "Same"
)

// UISpec configures the UI customization.
type UISpec struct {
	// LogoURL is the public URL of the logo.
	// +optional
	LogoURL string `json:"logoUrl,omitempty"`
}

// APIPortalAuthReference references an APIPortalAuth resource for authentication configuration.
type APIPortalAuthReference struct {
	// Name is the name of the APIPortalAuth resource.
	// +kubebuilder:validation:MaxLength=253
	Name string `json:"name"`
}

// OIDCConfigStatus is the OIDC configuration status.
type OIDCConfigStatus struct {
	// Generic indicates whether or not the APIPortal authentication relies on Generic OIDC.
	// +optional
	Generic bool `json:"generic,omitempty"`

	// Issuer is the OIDC issuer for accessing the exposed APIPortal WebUI.
	// +optional
	Issuer string `json:"issuer,omitempty"`

	// ClientID is the OIDC ClientID for accessing the exposed APIPortal WebUI.
	// +optional
	ClientID string `json:"clientId,omitempty"`

	// SecretName is the name of the secret containing the OIDC ClientSecret for accessing the exposed APIPortal WebUI.
	// +optional
	SecretName string `json:"secretName,omitempty"`

	// Scopes is the OIDC scopes for getting user attributes during the authentication to the exposed APIPortal WebUI.
	// +optional
	Scopes string `json:"scopes,omitempty"`

	// UserIDClaim is the name of the JWT claim containing the user ID.
	// +optional
	UserIDClaim string `json:"userIdClaim,omitempty"`

	// FirstnameClaim is the name of the JWT claim containing the user firstname.
	// +optional
	FirstnameClaim string `json:"firstnameClaim,omitempty"`

	// LastnameClaim is the name of the JWT claim containing the user lastname.
	// +optional
	LastnameClaim string `json:"lastnameClaim,omitempty"`

	// EmailClaim is the name of the JWT claim containing the user email.
	// +optional
	EmailClaim string `json:"emailClaim,omitempty"`

	// GroupsClaim is the name of the JWT claim containing the user groups.
	// +optional
	GroupsClaim string `json:"groupsClaim,omitempty"`

	// CompanyClaim is the name of the JWT claim containing the user company.
	// +optional
	CompanyClaim string `json:"companyClaim,omitempty"`

	// SyncedAttributes configure the user attributes to sync.
	// +optional
	SyncedAttributes []string `json:"syncedAttributes,omitempty"`
}

// APIPortalStatus is the status of an APIPortal.
type APIPortalStatus struct {
	Version  string       `json:"version,omitempty"`
	SyncedAt *metav1.Time `json:"syncedAt,omitempty"`

	// OIDC is the OIDC configuration for accessing the exposed APIPortal WebUI.
	// +optional
	OIDC *OIDCConfigStatus `json:"oidc,omitempty"`

	// Hash is a hash representing the APIPortal.
	Hash string `json:"hash,omitempty"`

	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// ResolvedAPICatalogItems is the list of APICatalogItems that are attached to this APIPortal.
	// +optional
	ResolvedAPICatalogItems []ResolvedAPICatalogItemReference `json:"resolvedApiCatalogItems,omitempty"`
}

// ResolvedAPICatalogItemReference references a resolved APICatalogItem.
type ResolvedAPICatalogItemReference struct {
	// Name of the APICatalogItem.
	Name string `json:"name"`

	// Namespace of the APICatalogItem.
	Namespace string `json:"namespace"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// APIPortalList defines a list of APIPortals.
type APIPortalList struct {
	metav1.TypeMeta `json:",inline"`
	// +optional
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []APIPortal `json:"items"`
}
