package provider

import (
	"context"

	"terraform-provider-aembit/internal/provider/models"

	"aembit.io/aembit"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &clientWorkloadsDataSource{}
	_ datasource.DataSourceWithConfigure = &clientWorkloadsDataSource{}
)

// NewClientWorkloadsDataSource is a helper function to simplify the provider implementation.
func NewClientWorkloadsDataSource() datasource.DataSource {
	return &clientWorkloadsDataSource{}
}

// clientWorkloadsDataSource is the data source implementation.
type clientWorkloadsDataSource struct {
	client *aembit.CloudClient
}

// Configure adds the provider configured client to the data source.
func (d *clientWorkloadsDataSource) Configure(
	_ context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	d.client = datasourceConfigure(req, resp)
}

// Metadata returns the data source type name.
func (d *clientWorkloadsDataSource) Metadata(
	_ context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_client_workloads"
}

// Schema defines the schema for the resource.
func (r *clientWorkloadsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		Description: "Manages client workloads.",
		Attributes: map[string]schema.Attribute{
			"resource_set_id": schema.StringAttribute{
				Description: "ResourceSet unique identifier to filter the Client Workloads.",
				Optional:    true,
				Computed:    true,
			},
			"client_workloads": schema.ListNestedAttribute{
				Description: "List of client workloads.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						// ID field is required for Terraform Framework acceptance testing.
						"id": schema.StringAttribute{
							Description: "Unique identifier of the client workload.",
							Computed:    true,
						},
						"resource_set_id": schema.StringAttribute{
							Description: "ResourceSet unique identifier of the Client Workload.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "User-provided name of the client workload.",
							Computed:    true,
						},
						"description": schema.StringAttribute{
							Description: "User-provided description of the client workload.",
							Computed:    true,
						},
						"is_active": schema.BoolAttribute{
							Description: "Active/Inactive status of the client workload.",
							Computed:    true,
						},
						"enforce_sso": schema.BoolAttribute{
							Description: "Whether SSO is enforced for MCP authorization. This is only applicable when the client workload identities use an MCP identity (`oauthRedirectUri`, `cimdClientId`, or `oauthClientId`), which cannot be mixed with other identity types.",
							Computed:    true,
						},
						"sso_identity_providers": schema.SetAttribute{
							Description: "Set of SSO Identity Provider IDs used for MCP authorization. This is only applicable to MCP client workloads (`oauthRedirectUri`, `cimdClientId`, or `oauthClientId`) when 'enforce_sso' is true.",
							ElementType: types.StringType,
							Computed:    true,
						},
						"identities": schema.SetNestedAttribute{
							Description: "Set of client workload identities.",
							Computed:    true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"type": schema.StringAttribute{
										Description: "Client identity type.",
										Computed:    true,
									},
									"value": schema.StringAttribute{
										Description: "Client identity value.",
										Computed:    true,
									},
									"claim_name": schema.StringAttribute{
										Description: "Client identity claim name. Applicable for oidcIdToken Client identity type.",
										Computed:    true,
									},
									"identity_provider_id": schema.StringAttribute{
										Description: "Identity Provider unique identifier. Applicable for userGroup Client identity type.",
										Computed:    true,
									},
								},
							},
						},
						"tags":     TagsComputedMapAttribute(),
						"tags_all": TagsAllMapAttribute(),
						"standalone_certificate_authority": schema.StringAttribute{
							Description: "Standalone Certificate Authority ID configured for this client workload.",
							Optional:    true,
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

// Read refreshes the Terraform state with the latest data.
func (d *clientWorkloadsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var state models.ClientWorkloadsDataSourceModel
	diags := req.Config.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resourceSetId := getResourceSetId(state.ResourceSetId, d.client)

	clientWorkloads, err := d.client.GetClientWorkloads(nil, &resourceSetId)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read Aembit Client Workloads",
			err.Error(),
		)
		return
	}

	state.ResourceSetId = types.StringValue(resourceSetId)

	// Map response body to model
	for _, clientWorkload := range clientWorkloads {
		clientWorkloadState := convertClientWorkloadDTOToModel(
			ctx,
			clientWorkload,
			&models.ClientWorkloadResourceModel{},
		)
		clientWorkloadState.Tags = newTagsModel(ctx, clientWorkload.Tags)
		state.ClientWorkloads = append(state.ClientWorkloads, clientWorkloadState)
	}

	// Set state
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}
