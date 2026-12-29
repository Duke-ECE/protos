package contract_test

import (
	"testing"

	_ "github.com/Duke-ECE/protos/gen/go/sandbox/v3"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

func TestLifecycleContract(t *testing.T) {
	d, err := protoregistry.GlobalFiles.FindDescriptorByName("sandbox.v3.WorkspaceLifecycleService")
	if err != nil {
		t.Fatal("missing lifecycle contract:", err)
	}
	s := d.(protoreflect.ServiceDescriptor)
	for _, method := range []string{
		"BindSessionWorkspace", "ListOwnedWorkspaces",
		"GetWorkspace", "RequestWorkspaceAction", "GetWorkspaceOperation",
		"BeginWorkspaceTask", "RenewWorkspaceTask", "EndWorkspaceTask", "ExecuteWorkspaceTool",
		"GetWorkspacePolicy", "UpdateWorkspacePolicy", "ListWorkspacePolicyRevisions",
		"RollbackWorkspacePolicy", "ListWorkspaces",
	} {
		if s.Methods().ByName(protoreflect.Name(method)) == nil {
			t.Errorf("missing RPC %s", method)
		}
	}
}

func TestIndependentWorkspaceIdentity(t *testing.T) {
	for message, fields := range map[string][]string{
		"WorkspaceView":                {"workspace_id"},
		"BindSessionWorkspaceRequest":  {"scope", "workspace_id"},
		"BindSessionWorkspaceResponse": {"workspace_id"},
		"ListOwnedWorkspacesRequest":   {"owner_id", "page_size", "page_token"},
		"OwnedWorkspace":               {"workspace_id", "title"},
		"ListWorkspacesResponse":       {"entries", "next_page_token"},
		"WorkspaceInventoryEntry":      {"workspace", "instance_id", "run_started_at", "paused_at", "sessions"},
		"WorkspaceSessionBinding":      {"session_id", "ended_at"},
	} {
		t.Run(message, func(t *testing.T) {
			descriptor, err := protoregistry.GlobalFiles.FindDescriptorByName(protoreflect.FullName("sandbox.v3." + message))
			if err != nil {
				t.Fatal(err)
			}
			for _, field := range fields {
				if descriptor.(protoreflect.MessageDescriptor).Fields().ByName(protoreflect.Name(field)) == nil {
					t.Errorf("missing %s", field)
				}
			}
		})
	}
}

func TestLifecycleMutationPreconditions(t *testing.T) {
	for message, fields := range map[string]map[string]protoreflect.Kind{
		"WorkspaceScope": {"session_id": protoreflect.StringKind, "owner_id": protoreflect.StringKind},
		"RequestWorkspaceActionRequest": {
			"scope": protoreflect.MessageKind, "request_id": protoreflect.StringKind,
			"expected_generation": protoreflect.Uint64Kind, "action": protoreflect.EnumKind,
		},
		"ExecuteWorkspaceToolRequest": {
			"scope": protoreflect.MessageKind, "task_id": protoreflect.StringKind,
			"lease_token": protoreflect.StringKind, "timeout_seconds": protoreflect.Int64Kind,
		},
		"UpdateWorkspacePolicyRequest": {
			"actor_id": protoreflect.StringKind, "request_id": protoreflect.StringKind,
			"expected_revision": protoreflect.Int64Kind, "policy": protoreflect.MessageKind,
		},
		"RollbackWorkspacePolicyRequest": {
			"actor_id": protoreflect.StringKind, "request_id": protoreflect.StringKind,
			"expected_revision": protoreflect.Int64Kind, "target_revision": protoreflect.Int64Kind,
		},
	} {
		t.Run(message, func(t *testing.T) {
			d, err := protoregistry.GlobalFiles.FindDescriptorByName(protoreflect.FullName("sandbox.v3." + message))
			if err != nil {
				t.Fatal(err)
			}
			m := d.(protoreflect.MessageDescriptor)
			for name, kind := range fields {
				f := m.Fields().ByName(protoreflect.Name(name))
				if f == nil || f.Kind() != kind {
					t.Errorf("missing or mistyped precondition %s", name)
				}
			}
		})
	}
}

func TestPolicyCatalogIsTyped(t *testing.T) {
	d, err := protoregistry.GlobalFiles.FindDescriptorByName("sandbox.v3.WorkspacePolicy")
	if err != nil {
		t.Fatal(err)
	}
	m := d.(protoreflect.MessageDescriptor)
	fields := []string{
		"idle_pause_enabled", "idle_timeout_seconds", "sleep_retention_seconds",
		"provider_lease_seconds", "renew_before_expiry_seconds", "max_continuous_run_seconds",
		"command_timeout_seconds", "task_heartbeat_seconds", "task_lease_timeout_seconds",
		"archive_timeout_seconds", "archive_max_attempts", "archive_retry_backoff_seconds",
		"archive_recovery_window_seconds", "provider_expiry_margin_seconds",
		"max_active_instances", "max_sleeping_instances", "archive_reserved_active_slots",
		"max_workspace_bytes", "max_file_bytes", "max_workspace_files", "archive_exclude_patterns",
		"archive_versions_to_keep", "workspace_auto_delete_enabled", "workspace_retention_days",
		"incomplete_upload_retention_hours", "reconcile_interval_seconds", "ui_poll_interval_seconds",
		"max_allocated_instances",
	}
	for i, name := range fields {
		f := m.Fields().ByName(protoreflect.Name(name))
		if f == nil {
			t.Errorf("missing policy setting %s", name)
			continue
		}
		kind := protoreflect.Int64Kind
		if name == "idle_pause_enabled" || name == "workspace_auto_delete_enabled" {
			kind = protoreflect.BoolKind
		} else if name == "archive_exclude_patterns" {
			kind = protoreflect.StringKind
			if !f.IsList() {
				t.Error("exclusion patterns must be repeated")
			}
		}
		if f.Kind() != kind || int(f.Number()) != i+1 {
			t.Errorf("changed wire type/tag for %s", name)
		}
		if name == "max_allocated_instances" && !f.HasOptionalKeyword() {
			t.Error("capacity policy must distinguish unlimited zero from an omitted setting")
		}
	}
}
