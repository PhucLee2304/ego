//go:build integration

package integration_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"ego/platform/httpx"
	"ego/services/learning/config"
	"ego/services/learning/internal/dto"
	"ego/services/learning/internal/model"
	"ego/services/learning/internal/repository"
	"ego/services/learning/internal/service"
)

func TestClassroomMembershipLifecycleAndFilters(t *testing.T) {
	db := learningTestDB(t)
	cfg := &config.AppConfig{MaxStudentsPerClass: 50}
	svc := service.New(repository.NewRepository(db), cfg, nil, testIdentityClient{}, nil, nil, nil, nil)
	ctx := context.Background()

	created, err := svc.CreateClassroom(ctx, "teacher-1", dto.CreateClassroomRequest{Name: "  Advanced Math  "})
	if err != nil || created.ID == 0 || created.Name != "Advanced Math" || !created.Active || created.Code == "" {
		t.Fatalf("create classroom: response=%#v err=%v", created, err)
	}
	if _, err := svc.RequestJoinClassroom(ctx, "teacher-1", dto.RequestJoinClassroomRequest{Code: created.Code}); !errors.Is(err, service.ErrTeacherCannotJoinClass) {
		t.Fatalf("teacher joining own classroom: %v", err)
	}

	pending, err := svc.RequestJoinClassroom(ctx, "student-1", dto.RequestJoinClassroomRequest{Code: created.Code})
	if err != nil || pending.Approved != nil {
		t.Fatalf("request join: response=%#v err=%v", pending, err)
	}
	requests, err := svc.GetJoinRequests(ctx, "teacher-1", created.ID)
	if err != nil || len(requests) != 1 || requests[0].User == nil || requests[0].User.ID != "student-1" {
		t.Fatalf("get join requests: response=%#v err=%v", requests, err)
	}

	rejected, err := svc.RejectMember(ctx, "teacher-1", created.ID, "student-1")
	if err != nil || rejected.Approved == nil || *rejected.Approved {
		t.Fatalf("reject member: response=%#v err=%v", rejected, err)
	}
	if _, err := svc.RequestJoinClassroom(ctx, "student-1", dto.RequestJoinClassroomRequest{Code: created.Code}); err != nil {
		t.Fatalf("request again after rejection: %v", err)
	}
	if _, err := svc.ApproveMember(ctx, "teacher-2", created.ID, "student-1"); !errors.Is(err, service.ErrClassroomForbidden) {
		t.Fatalf("another teacher approving member: %v", err)
	}
	approved, err := svc.ApproveMember(ctx, "teacher-1", created.ID, "student-1")
	if err != nil || approved.Approved == nil || !*approved.Approved || approved.JoinedAt == nil {
		t.Fatalf("approve member: response=%#v err=%v", approved, err)
	}
	cfg.MaxStudentsPerClass = 1
	if _, err := svc.RequestJoinClassroom(ctx, "student-2", dto.RequestJoinClassroomRequest{Code: created.Code}); !errors.Is(err, service.ErrClassroomCapacityFull) {
		t.Fatalf("join full classroom: %v", err)
	}
	cfg.MaxStudentsPerClass = 50

	active := true
	studentQuery := dto.ClassroomsQuery{Active: &active}
	studentQuery.Normalize()
	studentClasses, total, err := svc.GetMyClassrooms(ctx, "student-1", studentQuery)
	if err != nil || total != 1 || len(studentClasses) != 1 || studentClasses[0].ID != created.ID {
		t.Fatalf("filter student classrooms: response=%#v total=%d err=%v", studentClasses, total, err)
	}
	teacherQuery := dto.ClassroomsQuery{Query: "advanced"}
	teacherQuery.Normalize()
	teacherClasses, _, err := svc.GetMyClassrooms(ctx, "teacher-1", teacherQuery)
	if err != nil || len(teacherClasses) != 1 || teacherClasses[0].ID != created.ID {
		t.Fatalf("filter teacher classrooms: response=%#v err=%v", teacherClasses, err)
	}
	teacherNameQuery := dto.ClassroomsQuery{Query: "teacher"}
	teacherNameQuery.Normalize()
	teacherNameClasses, _, err := svc.GetClassrooms(ctx, teacherNameQuery)
	if err != nil || len(teacherNameClasses) != 1 || teacherNameClasses[0].ID != created.ID {
		t.Fatalf("search classrooms by teacher name: response=%#v err=%v", teacherNameClasses, err)
	}

	if err := svc.RemoveMember(ctx, "teacher-1", created.ID, "student-1"); err != nil {
		t.Fatalf("remove member: %v", err)
	}
	studentQuery = dto.ClassroomsQuery{}
	studentQuery.Normalize()
	studentClasses, _, err = svc.GetMyClassrooms(ctx, "student-1", studentQuery)
	if err != nil || len(studentClasses) != 0 {
		t.Fatalf("removed member still has classroom access: response=%#v err=%v", studentClasses, err)
	}
	if _, err := svc.RequestJoinClassroom(ctx, "student-1", dto.RequestJoinClassroomRequest{Code: created.Code}); err != nil {
		t.Fatalf("request again after removal: %v", err)
	}
	archived, err := svc.ArchiveClassroom(ctx, "teacher-1", created.ID)
	if err != nil || archived.Active {
		t.Fatalf("archive classroom: response=%#v err=%v", archived, err)
	}
	if _, err := svc.RequestJoinClassroom(ctx, "student-2", dto.RequestJoinClassroomRequest{Code: created.Code}); !errors.Is(err, service.ErrClassroomNotActive) {
		t.Fatalf("join archived classroom: %v", err)
	}
	inactive := false
	archivedQuery := dto.ClassroomsQuery{Active: &inactive}
	archivedQuery.Normalize()
	archivedClasses, _, err := svc.GetMyClassrooms(ctx, "teacher-1", archivedQuery)
	if err != nil || len(archivedClasses) != 1 || archivedClasses[0].ID != created.ID {
		t.Fatalf("filter archived classrooms: response=%#v err=%v", archivedClasses, err)
	}
}

// Duyệt đồng thời nhiều yêu cầu hơn số chỗ còn lại: sĩ số không được vượt giới hạn, các yêu
// cầu bị từ chối vì đủ chỗ vẫn chờ duyệt.
func TestApproveMemberKeepsClassroomCapacity(t *testing.T) {
	const capacity, requests = 5, 15
	db := learningTestDB(t)
	cfg := &config.AppConfig{MaxStudentsPerClass: capacity}
	svc := service.New(repository.NewRepository(db), cfg, nil, testIdentityClient{}, nil, nil, nil, nil)
	ctx := context.Background()

	created, err := svc.CreateClassroom(ctx, "teacher-1", dto.CreateClassroomRequest{Name: "Capacity"})
	if err != nil {
		t.Fatal(err)
	}
	for i := range requests {
		if _, err := svc.RequestJoinClassroom(ctx, fmt.Sprintf("student-%d", i), dto.RequestJoinClassroomRequest{Code: created.Code}); err != nil {
			t.Fatalf("request join %d: %v", i, err)
		}
	}

	errs := make([]*httpx.HTTPError, requests)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range requests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = svc.ApproveMember(ctx, "teacher-1", created.ID, fmt.Sprintf("student-%d", i))
		}()
	}
	close(start)
	wg.Wait()

	approvedStudent, succeeded := "", 0
	for i, err := range errs {
		if err == nil {
			succeeded++
			approvedStudent = fmt.Sprintf("student-%d", i)
		} else if !errors.Is(err, service.ErrClassroomCapacityFull) {
			t.Fatalf("approve %d: %v", i, err)
		}
	}
	if succeeded != capacity {
		t.Fatalf("approved %d members, want %d", succeeded, capacity)
	}
	var approved, pending int64
	db.Model(&model.Member{}).Where("classroom_id = ? AND approved = ?", created.ID, true).Count(&approved)
	db.Model(&model.Member{}).Where("classroom_id = ? AND approved IS NULL", created.ID).Count(&pending)
	if approved != capacity || pending != requests-capacity {
		t.Fatalf("approved=%d pending=%d", approved, pending)
	}

	// Lớp đã đủ: duyệt lại thành viên cũ vẫn được; xóa một người thì có chỗ cho người kế tiếp.
	if _, err := svc.ApproveMember(ctx, "teacher-1", created.ID, approvedStudent); err != nil {
		t.Fatalf("approve existing member again: %v", err)
	}
	waiting, err := svc.GetJoinRequests(ctx, "teacher-1", created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RemoveMember(ctx, "teacher-1", created.ID, approvedStudent); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ApproveMember(ctx, "teacher-1", created.ID, waiting[0].User.ID); err != nil {
		t.Fatalf("approve after a seat is freed: %v", err)
	}
}
