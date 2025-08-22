package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// PutSchemaInput represents the PutSchemaInput schema from the OpenAPI specification
type PutSchemaInput struct {
	Definition interface{} `json:"definition"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// CreatePolicyTemplateInput represents the CreatePolicyTemplateInput schema from the OpenAPI specification
type CreatePolicyTemplateInput struct {
	Clienttoken interface{} `json:"clientToken,omitempty"`
	Description interface{} `json:"description,omitempty"`
	Policystoreid interface{} `json:"policyStoreId"`
	Statement interface{} `json:"statement"`
}

// GetPolicyOutput represents the GetPolicyOutput schema from the OpenAPI specification
type GetPolicyOutput struct {
	Policystoreid interface{} `json:"policyStoreId"`
	Policytype interface{} `json:"policyType"`
	Principal interface{} `json:"principal,omitempty"`
	Resource interface{} `json:"resource,omitempty"`
	Createddate interface{} `json:"createdDate"`
	Definition interface{} `json:"definition"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policyid interface{} `json:"policyId"`
}

// ListPolicyTemplatesOutput represents the ListPolicyTemplatesOutput schema from the OpenAPI specification
type ListPolicyTemplatesOutput struct {
	Nexttoken interface{} `json:"nextToken,omitempty"`
	Policytemplates interface{} `json:"policyTemplates"`
}

// IsAuthorizedOutput represents the IsAuthorizedOutput schema from the OpenAPI specification
type IsAuthorizedOutput struct {
	Decision interface{} `json:"decision"`
	Determiningpolicies interface{} `json:"determiningPolicies"`
	Errors interface{} `json:"errors"`
}

// ContextDefinition represents the ContextDefinition schema from the OpenAPI specification
type ContextDefinition struct {
	Contextmap interface{} `json:"contextMap,omitempty"`
}

// ListPoliciesInput represents the ListPoliciesInput schema from the OpenAPI specification
type ListPoliciesInput struct {
	Nexttoken interface{} `json:"nextToken,omitempty"`
	Policystoreid interface{} `json:"policyStoreId"`
	Filter interface{} `json:"filter,omitempty"`
	Maxresults interface{} `json:"maxResults,omitempty"`
}

// GetPolicyInput represents the GetPolicyInput schema from the OpenAPI specification
type GetPolicyInput struct {
	Policystoreid interface{} `json:"policyStoreId"`
	Policyid interface{} `json:"policyId"`
}

// PolicyStoreItem represents the PolicyStoreItem schema from the OpenAPI specification
type PolicyStoreItem struct {
	Arn interface{} `json:"arn"`
	Createddate interface{} `json:"createdDate"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// GetSchemaInput represents the GetSchemaInput schema from the OpenAPI specification
type GetSchemaInput struct {
	Policystoreid interface{} `json:"policyStoreId"`
}

// EvaluationErrorItem represents the EvaluationErrorItem schema from the OpenAPI specification
type EvaluationErrorItem struct {
	Errordescription interface{} `json:"errorDescription"`
}

// DeletePolicyInput represents the DeletePolicyInput schema from the OpenAPI specification
type DeletePolicyInput struct {
	Policyid interface{} `json:"policyId"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// UpdateStaticPolicyDefinition represents the UpdateStaticPolicyDefinition schema from the OpenAPI specification
type UpdateStaticPolicyDefinition struct {
	Statement interface{} `json:"statement"`
	Description interface{} `json:"description,omitempty"`
}

// GetPolicyStoreInput represents the GetPolicyStoreInput schema from the OpenAPI specification
type GetPolicyStoreInput struct {
	Policystoreid interface{} `json:"policyStoreId"`
}

// UpdatePolicyDefinition represents the UpdatePolicyDefinition schema from the OpenAPI specification
type UpdatePolicyDefinition struct {
	Static interface{} `json:"static,omitempty"`
}

// IdentitySourceItem represents the IdentitySourceItem schema from the OpenAPI specification
type IdentitySourceItem struct {
	Principalentitytype interface{} `json:"principalEntityType"`
	Createddate interface{} `json:"createdDate"`
	Details interface{} `json:"details"`
	Identitysourceid interface{} `json:"identitySourceId"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// ListPolicyTemplatesInput represents the ListPolicyTemplatesInput schema from the OpenAPI specification
type ListPolicyTemplatesInput struct {
	Maxresults interface{} `json:"maxResults,omitempty"`
	Nexttoken interface{} `json:"nextToken,omitempty"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// PolicyDefinitionDetail represents the PolicyDefinitionDetail schema from the OpenAPI specification
type PolicyDefinitionDetail struct {
	Static interface{} `json:"static,omitempty"`
	Templatelinked interface{} `json:"templateLinked,omitempty"`
}

// DeleteIdentitySourceInput represents the DeleteIdentitySourceInput schema from the OpenAPI specification
type DeleteIdentitySourceInput struct {
	Identitysourceid interface{} `json:"identitySourceId"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// EntityIdentifier represents the EntityIdentifier schema from the OpenAPI specification
type EntityIdentifier struct {
	Entityid interface{} `json:"entityId"`
	Entitytype interface{} `json:"entityType"`
}

// PutSchemaOutput represents the PutSchemaOutput schema from the OpenAPI specification
type PutSchemaOutput struct {
	Namespaces interface{} `json:"namespaces"`
	Policystoreid interface{} `json:"policyStoreId"`
	Createddate interface{} `json:"createdDate"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
}

// PolicyDefinitionItem represents the PolicyDefinitionItem schema from the OpenAPI specification
type PolicyDefinitionItem struct {
	Static interface{} `json:"static,omitempty"`
	Templatelinked interface{} `json:"templateLinked,omitempty"`
}

// GetIdentitySourceInput represents the GetIdentitySourceInput schema from the OpenAPI specification
type GetIdentitySourceInput struct {
	Identitysourceid interface{} `json:"identitySourceId"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// UpdateCognitoUserPoolConfiguration represents the UpdateCognitoUserPoolConfiguration schema from the OpenAPI specification
type UpdateCognitoUserPoolConfiguration struct {
	Userpoolarn interface{} `json:"userPoolArn"`
	Clientids interface{} `json:"clientIds,omitempty"`
}

// UpdatePolicyTemplateInput represents the UpdatePolicyTemplateInput schema from the OpenAPI specification
type UpdatePolicyTemplateInput struct {
	Description interface{} `json:"description,omitempty"`
	Policystoreid interface{} `json:"policyStoreId"`
	Policytemplateid interface{} `json:"policyTemplateId"`
	Statement interface{} `json:"statement"`
}

// CreateIdentitySourceOutput represents the CreateIdentitySourceOutput schema from the OpenAPI specification
type CreateIdentitySourceOutput struct {
	Policystoreid interface{} `json:"policyStoreId"`
	Createddate interface{} `json:"createdDate"`
	Identitysourceid interface{} `json:"identitySourceId"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
}

// UpdateIdentitySourceOutput represents the UpdateIdentitySourceOutput schema from the OpenAPI specification
type UpdateIdentitySourceOutput struct {
	Identitysourceid interface{} `json:"identitySourceId"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policystoreid interface{} `json:"policyStoreId"`
	Createddate interface{} `json:"createdDate"`
}

// TemplateLinkedPolicyDefinition represents the TemplateLinkedPolicyDefinition schema from the OpenAPI specification
type TemplateLinkedPolicyDefinition struct {
	Resource interface{} `json:"resource,omitempty"`
	Policytemplateid interface{} `json:"policyTemplateId"`
	Principal interface{} `json:"principal,omitempty"`
}

// AttributeValue represents the AttributeValue schema from the OpenAPI specification
type AttributeValue struct {
	Entityidentifier interface{} `json:"entityIdentifier,omitempty"`
	Long interface{} `json:"long,omitempty"`
	Record interface{} `json:"record,omitempty"`
	Set interface{} `json:"set,omitempty"`
	StringField interface{} `json:"string,omitempty"`
	Boolean interface{} `json:"boolean,omitempty"`
}

// ListIdentitySourcesInput represents the ListIdentitySourcesInput schema from the OpenAPI specification
type ListIdentitySourcesInput struct {
	Filters interface{} `json:"filters,omitempty"`
	Maxresults interface{} `json:"maxResults,omitempty"`
	Nexttoken interface{} `json:"nextToken,omitempty"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// GetPolicyStoreOutput represents the GetPolicyStoreOutput schema from the OpenAPI specification
type GetPolicyStoreOutput struct {
	Validationsettings interface{} `json:"validationSettings"`
	Arn interface{} `json:"arn"`
	Createddate interface{} `json:"createdDate"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// ListIdentitySourcesOutput represents the ListIdentitySourcesOutput schema from the OpenAPI specification
type ListIdentitySourcesOutput struct {
	Identitysources interface{} `json:"identitySources"`
	Nexttoken interface{} `json:"nextToken,omitempty"`
}

// CognitoUserPoolConfiguration represents the CognitoUserPoolConfiguration schema from the OpenAPI specification
type CognitoUserPoolConfiguration struct {
	Clientids interface{} `json:"clientIds,omitempty"`
	Userpoolarn interface{} `json:"userPoolArn"`
}

// ContextMap represents the ContextMap schema from the OpenAPI specification
type ContextMap struct {
}

// GetPolicyTemplateOutput represents the GetPolicyTemplateOutput schema from the OpenAPI specification
type GetPolicyTemplateOutput struct {
	Policystoreid interface{} `json:"policyStoreId"`
	Policytemplateid interface{} `json:"policyTemplateId"`
	Statement interface{} `json:"statement"`
	Createddate interface{} `json:"createdDate"`
	Description interface{} `json:"description,omitempty"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
}

// TemplateLinkedPolicyDefinitionDetail represents the TemplateLinkedPolicyDefinitionDetail schema from the OpenAPI specification
type TemplateLinkedPolicyDefinitionDetail struct {
	Policytemplateid interface{} `json:"policyTemplateId"`
	Principal interface{} `json:"principal,omitempty"`
	Resource interface{} `json:"resource,omitempty"`
}

// ListPoliciesOutput represents the ListPoliciesOutput schema from the OpenAPI specification
type ListPoliciesOutput struct {
	Nexttoken interface{} `json:"nextToken,omitempty"`
	Policies interface{} `json:"policies"`
}

// EntitiesDefinition represents the EntitiesDefinition schema from the OpenAPI specification
type EntitiesDefinition struct {
	Entitylist interface{} `json:"entityList,omitempty"`
}

// UpdatePolicyStoreInput represents the UpdatePolicyStoreInput schema from the OpenAPI specification
type UpdatePolicyStoreInput struct {
	Policystoreid interface{} `json:"policyStoreId"`
	Validationsettings interface{} `json:"validationSettings"`
}

// EntityAttributes represents the EntityAttributes schema from the OpenAPI specification
type EntityAttributes struct {
}

// PolicyFilter represents the PolicyFilter schema from the OpenAPI specification
type PolicyFilter struct {
	Principal interface{} `json:"principal,omitempty"`
	Resource interface{} `json:"resource,omitempty"`
	Policytemplateid interface{} `json:"policyTemplateId,omitempty"`
	Policytype interface{} `json:"policyType,omitempty"`
}

// UpdatePolicyStoreOutput represents the UpdatePolicyStoreOutput schema from the OpenAPI specification
type UpdatePolicyStoreOutput struct {
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policystoreid interface{} `json:"policyStoreId"`
	Arn interface{} `json:"arn"`
	Createddate interface{} `json:"createdDate"`
}

// ListPolicyStoresOutput represents the ListPolicyStoresOutput schema from the OpenAPI specification
type ListPolicyStoresOutput struct {
	Nexttoken interface{} `json:"nextToken,omitempty"`
	Policystores interface{} `json:"policyStores"`
}

// IdentitySourceFilter represents the IdentitySourceFilter schema from the OpenAPI specification
type IdentitySourceFilter struct {
	Principalentitytype interface{} `json:"principalEntityType,omitempty"`
}

// CreatePolicyOutput represents the CreatePolicyOutput schema from the OpenAPI specification
type CreatePolicyOutput struct {
	Policystoreid interface{} `json:"policyStoreId"`
	Policytype interface{} `json:"policyType"`
	Principal interface{} `json:"principal,omitempty"`
	Resource interface{} `json:"resource,omitempty"`
	Createddate interface{} `json:"createdDate"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policyid interface{} `json:"policyId"`
}

// DeleteIdentitySourceOutput represents the DeleteIdentitySourceOutput schema from the OpenAPI specification
type DeleteIdentitySourceOutput struct {
}

// ListPolicyStoresInput represents the ListPolicyStoresInput schema from the OpenAPI specification
type ListPolicyStoresInput struct {
	Maxresults interface{} `json:"maxResults,omitempty"`
	Nexttoken interface{} `json:"nextToken,omitempty"`
}

// UpdatePolicyOutput represents the UpdatePolicyOutput schema from the OpenAPI specification
type UpdatePolicyOutput struct {
	Policytype interface{} `json:"policyType"`
	Principal interface{} `json:"principal,omitempty"`
	Resource interface{} `json:"resource,omitempty"`
	Createddate interface{} `json:"createdDate"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policyid interface{} `json:"policyId"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// Configuration represents the Configuration schema from the OpenAPI specification
type Configuration struct {
	Cognitouserpoolconfiguration interface{} `json:"cognitoUserPoolConfiguration,omitempty"`
}

// IsAuthorizedWithTokenOutput represents the IsAuthorizedWithTokenOutput schema from the OpenAPI specification
type IsAuthorizedWithTokenOutput struct {
	Errors interface{} `json:"errors"`
	Decision interface{} `json:"decision"`
	Determiningpolicies interface{} `json:"determiningPolicies"`
}

// UpdateConfiguration represents the UpdateConfiguration schema from the OpenAPI specification
type UpdateConfiguration struct {
	Cognitouserpoolconfiguration interface{} `json:"cognitoUserPoolConfiguration,omitempty"`
}

// EntityItem represents the EntityItem schema from the OpenAPI specification
type EntityItem struct {
	Identifier interface{} `json:"identifier"`
	Parents interface{} `json:"parents,omitempty"`
	Attributes interface{} `json:"attributes,omitempty"`
}

// EntityReference represents the EntityReference schema from the OpenAPI specification
type EntityReference struct {
	Unspecified interface{} `json:"unspecified,omitempty"`
	Identifier interface{} `json:"identifier,omitempty"`
}

// DeletePolicyTemplateOutput represents the DeletePolicyTemplateOutput schema from the OpenAPI specification
type DeletePolicyTemplateOutput struct {
}

// CreateIdentitySourceInput represents the CreateIdentitySourceInput schema from the OpenAPI specification
type CreateIdentitySourceInput struct {
	Principalentitytype interface{} `json:"principalEntityType,omitempty"`
	Clienttoken interface{} `json:"clientToken,omitempty"`
	Configuration interface{} `json:"configuration"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// DeterminingPolicyItem represents the DeterminingPolicyItem schema from the OpenAPI specification
type DeterminingPolicyItem struct {
	Policyid interface{} `json:"policyId"`
}

// UpdateIdentitySourceInput represents the UpdateIdentitySourceInput schema from the OpenAPI specification
type UpdateIdentitySourceInput struct {
	Principalentitytype interface{} `json:"principalEntityType,omitempty"`
	Updateconfiguration interface{} `json:"updateConfiguration"`
	Identitysourceid interface{} `json:"identitySourceId"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// CreatePolicyTemplateOutput represents the CreatePolicyTemplateOutput schema from the OpenAPI specification
type CreatePolicyTemplateOutput struct {
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policystoreid interface{} `json:"policyStoreId"`
	Policytemplateid interface{} `json:"policyTemplateId"`
	Createddate interface{} `json:"createdDate"`
}

// StaticPolicyDefinitionDetail represents the StaticPolicyDefinitionDetail schema from the OpenAPI specification
type StaticPolicyDefinitionDetail struct {
	Description interface{} `json:"description,omitempty"`
	Statement interface{} `json:"statement"`
}

// DeletePolicyTemplateInput represents the DeletePolicyTemplateInput schema from the OpenAPI specification
type DeletePolicyTemplateInput struct {
	Policystoreid interface{} `json:"policyStoreId"`
	Policytemplateid interface{} `json:"policyTemplateId"`
}

// GetPolicyTemplateInput represents the GetPolicyTemplateInput schema from the OpenAPI specification
type GetPolicyTemplateInput struct {
	Policytemplateid interface{} `json:"policyTemplateId"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// DeletePolicyOutput represents the DeletePolicyOutput schema from the OpenAPI specification
type DeletePolicyOutput struct {
}

// TemplateLinkedPolicyDefinitionItem represents the TemplateLinkedPolicyDefinitionItem schema from the OpenAPI specification
type TemplateLinkedPolicyDefinitionItem struct {
	Policytemplateid interface{} `json:"policyTemplateId"`
	Principal interface{} `json:"principal,omitempty"`
	Resource interface{} `json:"resource,omitempty"`
}

// ActionIdentifier represents the ActionIdentifier schema from the OpenAPI specification
type ActionIdentifier struct {
	Actionid interface{} `json:"actionId"`
	Actiontype interface{} `json:"actionType"`
}

// IdentitySourceDetails represents the IdentitySourceDetails schema from the OpenAPI specification
type IdentitySourceDetails struct {
	Clientids interface{} `json:"clientIds,omitempty"`
	Discoveryurl interface{} `json:"discoveryUrl,omitempty"`
	Openidissuer interface{} `json:"openIdIssuer,omitempty"`
	Userpoolarn interface{} `json:"userPoolArn,omitempty"`
}

// CreatePolicyStoreOutput represents the CreatePolicyStoreOutput schema from the OpenAPI specification
type CreatePolicyStoreOutput struct {
	Createddate interface{} `json:"createdDate"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policystoreid interface{} `json:"policyStoreId"`
	Arn interface{} `json:"arn"`
}

// PolicyItem represents the PolicyItem schema from the OpenAPI specification
type PolicyItem struct {
	Policystoreid interface{} `json:"policyStoreId"`
	Policytype interface{} `json:"policyType"`
	Principal interface{} `json:"principal,omitempty"`
	Resource interface{} `json:"resource,omitempty"`
	Createddate interface{} `json:"createdDate"`
	Definition interface{} `json:"definition"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policyid interface{} `json:"policyId"`
}

// CreatePolicyInput represents the CreatePolicyInput schema from the OpenAPI specification
type CreatePolicyInput struct {
	Policystoreid interface{} `json:"policyStoreId"`
	Clienttoken interface{} `json:"clientToken,omitempty"`
	Definition interface{} `json:"definition"`
}

// RecordAttribute represents the RecordAttribute schema from the OpenAPI specification
type RecordAttribute struct {
}

// PolicyTemplateItem represents the PolicyTemplateItem schema from the OpenAPI specification
type PolicyTemplateItem struct {
	Description interface{} `json:"description,omitempty"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policystoreid interface{} `json:"policyStoreId"`
	Policytemplateid interface{} `json:"policyTemplateId"`
	Createddate interface{} `json:"createdDate"`
}

// CreatePolicyStoreInput represents the CreatePolicyStoreInput schema from the OpenAPI specification
type CreatePolicyStoreInput struct {
	Clienttoken interface{} `json:"clientToken,omitempty"`
	Validationsettings interface{} `json:"validationSettings"`
}

// ValidationSettings represents the ValidationSettings schema from the OpenAPI specification
type ValidationSettings struct {
	Mode interface{} `json:"mode"`
}

// PolicyDefinition represents the PolicyDefinition schema from the OpenAPI specification
type PolicyDefinition struct {
	Static interface{} `json:"static,omitempty"`
	Templatelinked interface{} `json:"templateLinked,omitempty"`
}

// GetSchemaOutput represents the GetSchemaOutput schema from the OpenAPI specification
type GetSchemaOutput struct {
	Schema interface{} `json:"schema"`
	Createddate interface{} `json:"createdDate"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// UpdatePolicyInput represents the UpdatePolicyInput schema from the OpenAPI specification
type UpdatePolicyInput struct {
	Policystoreid interface{} `json:"policyStoreId"`
	Definition interface{} `json:"definition"`
	Policyid interface{} `json:"policyId"`
}

// IdentitySourceItemDetails represents the IdentitySourceItemDetails schema from the OpenAPI specification
type IdentitySourceItemDetails struct {
	Clientids interface{} `json:"clientIds,omitempty"`
	Discoveryurl interface{} `json:"discoveryUrl,omitempty"`
	Openidissuer interface{} `json:"openIdIssuer,omitempty"`
	Userpoolarn interface{} `json:"userPoolArn,omitempty"`
}

// IsAuthorizedInput represents the IsAuthorizedInput schema from the OpenAPI specification
type IsAuthorizedInput struct {
	Context interface{} `json:"context,omitempty"`
	Entities interface{} `json:"entities,omitempty"`
	Policystoreid interface{} `json:"policyStoreId"`
	Principal interface{} `json:"principal,omitempty"`
	Resource interface{} `json:"resource,omitempty"`
	Action interface{} `json:"action,omitempty"`
}

// UpdatePolicyTemplateOutput represents the UpdatePolicyTemplateOutput schema from the OpenAPI specification
type UpdatePolicyTemplateOutput struct {
	Policytemplateid interface{} `json:"policyTemplateId"`
	Createddate interface{} `json:"createdDate"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// DeletePolicyStoreInput represents the DeletePolicyStoreInput schema from the OpenAPI specification
type DeletePolicyStoreInput struct {
	Policystoreid interface{} `json:"policyStoreId"`
}

// DeletePolicyStoreOutput represents the DeletePolicyStoreOutput schema from the OpenAPI specification
type DeletePolicyStoreOutput struct {
}

// IsAuthorizedWithTokenInput represents the IsAuthorizedWithTokenInput schema from the OpenAPI specification
type IsAuthorizedWithTokenInput struct {
	Resource interface{} `json:"resource,omitempty"`
	Accesstoken interface{} `json:"accessToken,omitempty"`
	Action interface{} `json:"action,omitempty"`
	Context interface{} `json:"context,omitempty"`
	Entities interface{} `json:"entities,omitempty"`
	Identitytoken interface{} `json:"identityToken,omitempty"`
	Policystoreid interface{} `json:"policyStoreId"`
}

// StaticPolicyDefinitionItem represents the StaticPolicyDefinitionItem schema from the OpenAPI specification
type StaticPolicyDefinitionItem struct {
	Description interface{} `json:"description,omitempty"`
}

// GetIdentitySourceOutput represents the GetIdentitySourceOutput schema from the OpenAPI specification
type GetIdentitySourceOutput struct {
	Policystoreid interface{} `json:"policyStoreId"`
	Principalentitytype interface{} `json:"principalEntityType"`
	Createddate interface{} `json:"createdDate"`
	Details interface{} `json:"details"`
	Identitysourceid interface{} `json:"identitySourceId"`
	Lastupdateddate interface{} `json:"lastUpdatedDate"`
}

// StaticPolicyDefinition represents the StaticPolicyDefinition schema from the OpenAPI specification
type StaticPolicyDefinition struct {
	Description interface{} `json:"description,omitempty"`
	Statement interface{} `json:"statement"`
}

// SchemaDefinition represents the SchemaDefinition schema from the OpenAPI specification
type SchemaDefinition struct {
	Cedarjson interface{} `json:"cedarJson,omitempty"`
}
