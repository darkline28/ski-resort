package admin

import (
	"context"
	"errors"
)

var ErrInvalidInput = errors.New("invalid input")

type AdminRepository interface {
	GetDashboard(ctx context.Context) (Dashboard, error)
	GetEquipmentUnitHistory(ctx context.Context, unitID int) ([]EquipmentUnitEvent, error)
	ReplaceRentalUnit(ctx context.Context, actorID, bookingID, oldUnitID, newUnitID int, reason string) (*AdminEquipmentRental, error)
	// Clients
	GetClients(ctx context.Context) ([]Client, error)

	// Services
	GetServices(ctx context.Context) ([]ServiceModel, error)
	GetServiceByID(ctx context.Context, id int) (*ServiceModel, error)
	CreateService(ctx context.Context, params CreateServiceParams) (*ServiceModel, error)
	UpdateService(ctx context.Context, id int, params UpdateServiceParams) (*ServiceModel, error)
	DeleteService(ctx context.Context, id int) error

	// Instructors
	GetInstructorByID(ctx context.Context, id int) (*Instructor, error)
	GetInstructors(ctx context.Context) ([]Instructor, error)
	CreateInstructor(ctx context.Context, params CreateInstructorParams) (*Instructor, error)
	UpdateInstructor(ctx context.Context, id int, params UpdateInstructorParams) (*Instructor, error)
	DeleteInstructor(ctx context.Context, id int) error

	// Instructor services
	GetInstructorServices(ctx context.Context, instructorID int) ([]ServiceModel, error)
	AssignInstructorService(ctx context.Context, instructorID, serviceID int) error
	RemoveInstructorService(ctx context.Context, instructorID, serviceID int) error

	// Instructor schedules
	GetInstructorSchedules(ctx context.Context, instructorID int, filter ScheduleFilter) ([]InstructorSchedule, error)
	CreateInstructorSchedule(ctx context.Context, instructorID int, params CreateScheduleParams) (*InstructorSchedule, error)
	UpdateInstructorSchedule(ctx context.Context, instructorID, scheduleID int, params UpdateScheduleParams) (*InstructorSchedule, error)
	DeleteInstructorSchedule(ctx context.Context, instructorID, scheduleID int) error

	// Lesson bookings
	GetLessonBookings(ctx context.Context, filter LessonBookingFilter) ([]AdminLessonBooking, error)
	GetLessonBookingByID(ctx context.Context, id int) (*AdminLessonBooking, error)
	UpdateLessonBookingStatus(ctx context.Context, id int, status string) (*AdminLessonBooking, error)
	UpdateOwnLessonBookingStatus(ctx context.Context, userID, bookingID int, status string) (*InstructorBooking, error)

	// Equipment bookings
	GetEquipmentBookings(ctx context.Context, filter EquipmentBookingFilter) ([]AdminEquipmentRental, error)
	GetRentalConflicts(ctx context.Context) ([]RentalConflict, error)
	GetEquipmentBookingByID(ctx context.Context, id int) (*AdminEquipmentRental, error)
	UpdateEquipmentBookingStatus(ctx context.Context, actorID, id int, status string) (*AdminEquipmentRental, error)

	// Equipment
	GetEquipmentByID(ctx context.Context, id int) (*Equipment, error)
	GetEquipmentCategoryCode(ctx context.Context, id int) (string, error)
	CreateEquipment(ctx context.Context, params CreateEquipmentParams) (*Equipment, error)
	UpdateEquipment(ctx context.Context, id int, params UpdateEquipmentParams) (*Equipment, error)
	DeleteEquipment(ctx context.Context, id int) error

	// Equipment units
	GetEquipmentUnits(ctx context.Context, equipmentID *int) ([]EquipmentUnit, error)
	CreateEquipmentUnit(ctx context.Context, params CreateEquipmentUnitParams) (*EquipmentUnit, error)
	UpdateEquipmentUnit(ctx context.Context, id int, params UpdateEquipmentUnitParams) (*EquipmentUnit, error)

	// Equipment sets
	CreateEquipmentSet(ctx context.Context, params CreateEquipmentSetParams) (*EquipmentSet, error)
	UpdateEquipmentSet(ctx context.Context, id int, params UpdateEquipmentSetParams) (*EquipmentSet, error)
	DeleteEquipmentSet(ctx context.Context, id int) error
}

type Service struct {
	repo AdminRepository
}

func NewService(repo AdminRepository) *Service {
	return &Service{repo: repo}
}
