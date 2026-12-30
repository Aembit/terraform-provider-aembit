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
	_ datasource.DataSource              = &serverWorkloadsDataSource{}
	_ datasource.DataSourceWithConfigure = &serverWorkloadsDataSource{}
)

// NewServerWorkloadsDataSource is a helper function to simplify the provider implementation.
func NewServerWorkloadsDataSource() datasource.DataSource {
	return &serverWorkloadsDataSource{}
}

// serverWorkloadsDataSource is the data source implementation.
type serverWorkloadsDataSource struct {
	client *aembit.CloudClient
}

// Configure adds the provider configured client to the data source.
func (d *serverWorkloadsDataSource) Configure(
	_ context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	d.client = datasourceConfigure(req, resp)
}

// Metadata returns the data source type name.
func (d *serverWorkloadsDataSource) Metadata(
	_ context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_server_workloads"
}

// Schema defines the schema for the resource.
func (d *serverWorkloadsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		Description: "Manages an server workload.",
		Attributes: map[string]schema.Attribute{
			"resource_set_id": schema.StringAttribute{
				Description: "Unique identifier of the Resource Set.",
				Optional:    true,
				Computed:    true,
			},
			"server_workloads": schema.ListNestedAttribute{
				Description: "List of server workloads.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						// ID field is required for Terraform Framework acceptance testing.
						"id": schema.StringAttribute{
							Description: "Unique identifier of the server workload.",
							Computed:    true,
						},
						"resource_set_id": schema.StringAttribute{
							Description: "ResourceSet unique identifier of the Server Workload.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "User-provided name of the server workload.",
							Computed:    true,
						},
						"description": schema.StringAttribute{
							Description: "User-provided description of the server workload.",
							Computed:    true,
						},
						"is_active": schema.BoolAttribute{
							Description: "Active/Inactive status of the server workload.",
							Computed:    true,
						},
						"tags":     TagsComputedMapAttribute(),
						"tags_all": TagsAllMapAttribute(),
						"service_endpoint": schema.SingleNestedAttribute{
							Description: "Service endpoint details.",
							Computed:    true,
							Attributes: map[string]schema.Attribute{
								"external_id": schema.StringAttribute{
									Description: "Unique identifier of the service endpoint.",
									Computed:    true,
								},
								"id": schema.Int64Attribute{
									Description: "Number identifier of the service endpoint.",
									Computed:    true,
								},
								"host": schema.StringAttribute{
									Description: "hostname of the service endpoint.",
									Computed:    true,
								},
								"aembit_mcp_authorization_server_url": schema.StringAttribute{
									Description: "Aembit MCP Authorization Server URL",
									Computed:    true,
								},
								"aembit_mcp_connector_url": schema.StringAttribute{
									Description: "Aembit MCP Connector URL for the hosted MCP Identity Gateway (`https://<gateway-host>/mcp/<server-workload-id>`). " +
										"Populated only when `app_protocol` is `MCP`. If you use a custom MCP Identity Gateway host, replace the hostname and keep `/mcp/<server-workload-id>`.",
									Computed: true,
								},
								"port": schema.Int64Attribute{
									Description: "port of the service endpoint.",
									Computed:    true,
								},
								"app_protocol": schema.StringAttribute{
									Description: "protocol of the service endpoint.",
									Computed:    true,
								},
								"requested_port": schema.Int64Attribute{
									Description: "requested port of the service endpoint.",
									Computed:    true,
								},
								"requested_tls": schema.BoolAttribute{
									Description: "requested tls of the service endpoint.",
									Computed:    true,
								},
								"tls_verification": schema.StringAttribute{
									Description: "tls verification of the service endpoint.",
									Computed:    true,
								},
								"transport_protocol": schema.StringAttribute{
									Description: "transport protocol of the service endpoint.",
									Computed:    true,
								},
								"tls": schema.BoolAttribute{
									Description: "tls of the service endpoint.",
									Computed:    true,
								},
								"url_path": schema.StringAttribute{
									Description: "URL path of the Server Workload service endpoint. Supports single root `/`, multi-segment paths, and optional trailing slashes (e.g. `/mcp/` or `/api/v3/agentspace/mcp/`). <br>This value is applicable when the `app_protocol` is set to `OAuth` or `MCP`.",
									Computed:    true,
								},
								"http_headers": schema.MapAttribute{
									Description: "HTTP Headers are key-value pairs. A header value that contains a `${...}` template is a Dynamic header: Aembit Edge resolves the template on each request.",
									ElementType: types.StringType,
									Optional:    true,
								},
								"authentication_config": schema.SingleNestedAttribute{
									Description: "Service authentication details.",
									Computed:    true,
									Optional:    true,
									Attributes: map[string]schema.Attribute{
										"method": schema.StringAttribute{
											Description: "Service authentication method.",
											Computed:    true,
										},
										"scheme": schema.StringAttribute{
											Description: "Service authentication scheme.",
											Computed:    true,
										},
										"config": schema.StringAttribute{
											Description: "Service authentication config.",
											Computed:    true,
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

// Read refreshes the Terraform state with the latest data.
func (d *serverWorkloadsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var state models.ServerWorkloadsDataSourceModel
	diags := req.Config.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resourceSetId := getResourceSetId(state.ResourceSetId, d.client)

	serverWorkloads, err := d.client.GetServerWorkloads(nil, &resourceSetId)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read Aembit Server Workloads",
			err.Error(),
		)
		return
	}

	state.ResourceSetId = types.StringValue(resourceSetId)
	state.ServerWorkloads = make([]models.ServerWorkloadResourceModel, 0, len(serverWorkloads))

	// Map response body to model
	for _, serverWorkload := range serverWorkloads {
		serverWorkloadState := convertServerWorkloadDTOToModel(
			ctx,
			serverWorkload,
			&models.ServerWorkloadResourceModel{},
			d.client.Tenant,
			d.client.StackDomain,
		)
		serverWorkloadState.Tags = newTagsModel(ctx, serverWorkload.Tags)
		state.ServerWorkloads = append(state.ServerWorkloads, serverWorkloadState)
	}

	// Set state
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}
