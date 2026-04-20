package proxmox

import (
	"context"
	"fmt"

	pxapi "github.com/Telmate/proxmox-api-go/proxmox"
)

// ListTemplates lists all VM templates in the cluster
func (client *Client) ListTemplates(ctx context.Context) ([]*VMContext, error) {
	// Get all guests
	guests, err := pxapi.ListGuests(ctx, client.apiClient)
	if err != nil {
		return nil, NewAPIError("ListTemplates", err)
	}

	var templates []*VMContext

	// Filter for templates only
	for guestID, rawGuest := range guests {
		// Check if this is a template
		if !rawGuest.GetTemplate() {
			continue
		}

		template := &VMContext{
			ID:     GuestID(guestID),
			Node:   NodeName(rawGuest.GetNode()),
			VMType: string(rawGuest.GetType()),
			Name:   string(rawGuest.GetName()),
			Status: "template", // Templates are shown as template status
		}

		templates = append(templates, template)
	}

	return templates, nil
}

// TemplateExists checks if a template with the given ID exists
func (client *Client) TemplateExists(ctx context.Context, templateID int) (bool, error) {
	if templateID <= 0 {
		return false, fmt.Errorf("invalid template ID: %d", templateID)
	}

	// Try to get the VM reference
	vmRef, err := client.apiClient.GetVmRefById(ctx, pxapi.GuestID(templateID))
	if err != nil {
		// VM not found
		return false, nil
	}

	// Check if it's actually a template
	vmConfig, err := client.apiClient.GetVmConfig(ctx, vmRef)
	if err != nil {
		return false, NewAPIError("TemplateExists", err)
	}

	// Check if template flag is set
	if template, ok := vmConfig["template"].(float64); ok {
		return template == 1, nil
	}

	return false, nil
}

// ConvertToTemplate converts a VM to a template
// WARNING: This operation is irreversible!
func (client *Client) ConvertToTemplate(ctx context.Context, vmID int) error {
	if vmID <= 0 {
		return fmt.Errorf("invalid VM ID: %d", vmID)
	}

	vmRef, err := client.apiClient.GetVmRefById(ctx, pxapi.GuestID(vmID))
	if err != nil {
		return NewAPIError("ConvertToTemplate", fmt.Errorf("failed to find VM %d: %w", vmID, err))
	}

	// Check if VM is already a template
	vmConfig, err := client.apiClient.GetVmConfig(ctx, vmRef)
	if err != nil {
		return NewAPIError("ConvertToTemplate", err)
	}

	if template, ok := vmConfig["template"].(float64); ok && template == 1 {
		return fmt.Errorf("VM %d is already a template", vmID)
	}

	// Convert to template
	err = client.apiClient.CreateTemplate(ctx, vmRef)
	if err != nil {
		return NewAPIError("ConvertToTemplate", err)
	}

	return nil
}
