package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type student struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type AddStudentInput struct {
	Name  string `json:"name" jsonschema:"Student's name"`
	Phone string `json:"phone" jsonschema:"Student's phone number"`
}

type AddStudentOutput struct {
	student
}

func addStudent(
	ctx context.Context,
	req *sdk.CallToolRequest,
	input AddStudentInput,
) (*sdk.CallToolResult, AddStudentOutput, error) {
	return nil, AddStudentOutput{
		ID:    "123",
		Name:  "Gaudiot",
		Phone: "(81) 91234-5678",
	}, nil
}

type ListStudentsInput struct {
	Page int `json:"page" jsonschema:"Zero-based page number; 0 is the first page"`
}

type ListStudentsOutput struct {
	Students    []student `json:"students"`
	HasNextPage bool      `json:"has_next_page"`
}

func listStudents(
	ctx context.Context,
	req *sdk.CallToolRequest,
	input ListStudentsInput,
) (*sdk.CallToolResult, ListStudentsOutput, error) {
	return nil, ListStudentsOutput{}, nil
}

type SubmitInvoiceInput struct {
	StudentName     string `json:"student_name" jsonschema:"Name of the student"`
	AmountInHundred int    `json:"amount" jsonschema:"Invoice amount as an integer in hundreds."`
}

type SubmitInvoiceOutput struct {
	ID      string  `json:"id"`
	Student student `json:"student"`
	Amount  string  `json:"amount"`
}

func submitInvoice(
	ctx context.Context,
	req *sdk.CallToolRequest,
	input SubmitInvoiceInput,
) (*sdk.CallToolResult, SubmitInvoiceOutput, error) {
	return nil, SubmitInvoiceOutput{}, nil
}
