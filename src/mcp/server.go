package mcp

import sdk "github.com/modelcontextprotocol/go-sdk/mcp"

func NewServer() *sdk.Server {
	server := sdk.NewServer(
		&sdk.Implementation{
			Name:    "pact",
			Version: "0.1.0",
		},
		nil,
	)

	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        "add_student",
			Description: "add a student to PACT",
		},
		addStudent,
	)

	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        "list_students",
			Description: "list students in PACT",
		},
		listStudents,
	)

	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        "submit_invoice",
			Description: "Submit invoice details extracted by the assistant.",
		},
		submitInvoice,
	)

	return server
}
