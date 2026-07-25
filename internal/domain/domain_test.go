package domain

import "testing"

func TestRoleHierarchy(t *testing.T) {
	if !RoleSuper.CanManage(RoleAdmin) {
		t.Fatal("super should be able to manage admin")
	}
	if !RoleAdmin.CanManage(RoleReviewer) {
		t.Fatal("admin should be able to manage reviewer")
	}
	if RoleReviewer.CanManage(RoleAdmin) {
		t.Fatal("reviewer must not be able to manage admin")
	}
	if RoleMember.CanManage(RoleMember) {
		t.Fatal("a role must not manage itself through hierarchy")
	}
}

func TestRoleCapabilities(t *testing.T) {
	if !RoleReviewer.CanCreateTask() {
		t.Fatal("reviewer should be able to create tasks")
	}
	if RoleMember.CanCreateTask() {
		t.Fatal("member must not create tasks")
	}
	if RoleReviewer.CanClaimTask() {
		t.Fatal("reviewer must remain separated from task claiming")
	}
	if !RoleMember.CanClaimTask() {
		t.Fatal("member should be able to claim tasks")
	}
}

func TestAllTaskStatusesAreRegistered(t *testing.T) {
	statuses := []TaskStatus{
		StatusPendingReview, StatusRevisionNeeded, StatusScheduled, StatusOpen,
		StatusClaimed, StatusWaitingReview, StatusSubmissionFix, StatusCompleted,
		StatusVoided,
	}
	for _, status := range statuses {
		if !ValidStatuses[status] {
			t.Fatalf("status %q is not registered", status)
		}
	}
}
