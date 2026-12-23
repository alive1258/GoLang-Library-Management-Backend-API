package constants

const (
	RoleAdmin     = "ADMIN"
	RoleLibrarian = "LIBRARIAN"
	RoleMember    = "MEMBER"

	UserStatusActive   = "ACTIVE"
	UserStatusInactive = "INACTIVE"
	UserStatusBlocked  = "BLOCKED"

	CopyStatusAvailable   = "AVAILABLE"
	CopyStatusBorrowed    = "BORROWED"
	CopyStatusReserved    = "RESERVED"
	CopyStatusLost        = "LOST"
	CopyStatusDamaged     = "DAMAGED"
	CopyStatusMaintenance = "MAINTENANCE"

	LoanStatusActive   = "ACTIVE"
	LoanStatusReturned = "RETURNED"
	LoanStatusOverdue  = "OVERDUE"
	LoanStatusLost     = "LOST"

	ReservationStatusPending   = "PENDING"
	ReservationStatusReady     = "READY"
	ReservationStatusFulfilled = "FULFILLED"
	ReservationStatusCancelled = "CANCELLED"
	ReservationStatusExpired   = "EXPIRED"

	FineStatusUnpaid        = "UNPAID"
	FineStatusPartiallyPaid = "PARTIALLY_PAID"
	FineStatusPaid          = "PAID"
	FineStatusWaived        = "WAIVED"
)