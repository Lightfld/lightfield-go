// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package githubcomlightfldlightfieldgo_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/Lightfld/lightfield-go"
	"github.com/Lightfld/lightfield-go/internal/testutil"
	"github.com/Lightfld/lightfield-go/option"
)

func TestWorkspacePolicyGet(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := githubcomlightfldlightfieldgo.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.WorkspacePolicy.Get(context.TODO())
	if err != nil {
		var apierr *githubcomlightfldlightfieldgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWorkspacePolicyUpdateWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := githubcomlightfldlightfieldgo.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.WorkspacePolicy.Update(context.TODO(), githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParams{
		Config: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfig{
			Areas: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreas{
				Automations: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomations{
					Edit: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEdit{
						Agent: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgent{
							Channels: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannels{
								Automation: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomation{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomationRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Imessage: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessage{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessageRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Mcp: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcp{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcpRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Slack: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlack{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlackRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Telegram: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegram{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegramRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Web: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWeb{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWebRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
							},
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentRole{
								Limit: "OWNER",
							},
							Status: "ALLOWED",
						},
						API: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPI{
							Status: "ALLOWED",
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPIRole{
								Limit: "OWNER",
							},
						},
						Ui: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUi{
							Status: "ALLOWED",
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUiRole{
								Limit: "OWNER",
							},
						},
					},
				},
				ConnectedAccounts: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccounts{
					Edit: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEdit{
						Agent: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgent{
							Channels: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannels{
								Automation: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomation{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomationRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Imessage: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessage{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessageRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Mcp: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcp{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcpRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Slack: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlack{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlackRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Telegram: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegram{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegramRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Web: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWeb{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWebRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
							},
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentRole{
								Limit: "OWNER",
							},
							Status: "ALLOWED",
						},
						API: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPI{
							Status: "ALLOWED",
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPIRole{
								Limit: "OWNER",
							},
						},
						Ui: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUi{
							Status: "ALLOWED",
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUiRole{
								Limit: "OWNER",
							},
						},
					},
					Settings: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettings{
						AccountContactRecordCreationAction: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction{
							DefaultValue: "SUGGEST",
							Limit:        "SUGGEST",
						},
						AccountRecordCreation: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountRecordCreation{
							DefaultValue: "OFF",
							Limit:        "OFF",
						},
						BackfillMonths: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsBackfillMonths{
							DefaultValue: githubcomlightfldlightfieldgo.Int(0),
							Limit:        githubcomlightfldlightfieldgo.Int(0),
						},
						ContactRecordCreation: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsContactRecordCreation{
							DefaultValue: "OFF",
							Limit:        "OFF",
						},
						DefaultInteractionPrivacySettings: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings{
							DefaultValue: "METADATA",
							Limit:        "METADATA",
						},
						IncludeInternalMeetings: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsIncludeInternalMeetings{
							DefaultValue: githubcomlightfldlightfieldgo.Bool(true),
							Limit:        githubcomlightfldlightfieldgo.Bool(true),
						},
						SalesInteractionDomains: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsSalesInteractionDomains{
							DefaultValue: "NON_PUBLIC_ONLY",
							Limit:        "NON_PUBLIC_ONLY",
						},
					},
				},
				Connections: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnections{
					Edit: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEdit{
						Agent: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgent{
							Channels: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannels{
								Automation: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomation{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomationRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Imessage: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessage{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessageRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Mcp: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcp{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcpRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Slack: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlack{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlackRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Telegram: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegram{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegramRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Web: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWeb{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWebRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
							},
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentRole{
								Limit: "OWNER",
							},
							Status: "ALLOWED",
						},
						API: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPI{
							Status: "ALLOWED",
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPIRole{
								Limit: "OWNER",
							},
						},
						Ui: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUi{
							Status: "ALLOWED",
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUiRole{
								Limit: "OWNER",
							},
						},
					},
					Settings: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsSettings{
						Mcp: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcp{
							Catalog: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalog{
								Servers: map[string]githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalogServer{
									"foo": {
										Status: "ALLOWED",
									},
								},
								Status: "ALLOWED",
							},
							Custom: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustom{
								Servers: map[string]githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustomServer{
									"foo": {
										Status: "ALLOWED",
									},
								},
								Status: "ALLOWED",
							},
							Status: "ALLOWED",
						},
					},
				},
				DataModel: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModel{
					Edit: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEdit{
						Agent: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgent{
							Channels: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannels{
								Automation: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomation{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomationRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Imessage: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessage{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessageRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Mcp: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcp{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcpRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Slack: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlack{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlackRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Telegram: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegram{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegramRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
								Web: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWeb{
									Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWebRole{
										Limit: "OWNER",
									},
									Status: "ALLOWED",
								},
							},
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentRole{
								Limit: "OWNER",
							},
							Status: "ALLOWED",
						},
						API: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPI{
							Status: "ALLOWED",
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPIRole{
								Limit: "OWNER",
							},
						},
						Ui: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditUi{
							Status: "ALLOWED",
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigAreasDataModelEditUiRole{
								Limit: "OWNER",
							},
						},
					},
				},
			},
			Edit: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEdit{
				Agent: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgent{
					Status: "ALLOWED",
					Channels: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannels{
						Automation: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomation{
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomationRole{
								Limit: "OWNER",
							},
							Status: "ALLOWED",
						},
						Imessage: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessage{
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessageRole{
								Limit: "OWNER",
							},
							Status: "ALLOWED",
						},
						Mcp: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcp{
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcpRole{
								Limit: "OWNER",
							},
							Status: "ALLOWED",
						},
						Slack: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlack{
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlackRole{
								Limit: "OWNER",
							},
							Status: "ALLOWED",
						},
						Telegram: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegram{
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegramRole{
								Limit: "OWNER",
							},
							Status: "ALLOWED",
						},
						Web: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannelsWeb{
							Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentChannelsWebRole{
								Limit: "OWNER",
							},
							Status: "ALLOWED",
						},
					},
					Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAgentRole{
						Limit: "OWNER",
					},
				},
				API: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAPI{
					Status: "ALLOWED",
					Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditAPIRole{
						Limit: "OWNER",
					},
				},
				Ui: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditUi{
					Status: "ALLOWED",
					Role: githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParamsConfigEditUiRole{
						Limit: "OWNER",
					},
				},
			},
		},
	})
	if err != nil {
		var apierr *githubcomlightfldlightfieldgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
