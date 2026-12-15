package models

// Permission adalah kode permission; daftar mengikuti db/seeds/seed.sql (26 permission).
type Permission string

const (
	UserManage              Permission = "user.manage"
	SettingsManage          Permission = "settings.manage"
	AuditRead               Permission = "audit.read"
	ImportManage            Permission = "import.manage"
	BranchManage            Permission = "branch.manage"
	CatalogRead             Permission = "catalog.read"
	CatalogWrite            Permission = "catalog.write"
	CopyWrite               Permission = "copy.write"
	MemberRead              Permission = "member.read"
	MemberWrite             Permission = "member.write"
	LoanProcess             Permission = "loan.process"
	LoanRead                Permission = "loan.read"
	ReservationManage       Permission = "reservation.manage"
	FineRead                Permission = "fine.read"
	FineRecord              Permission = "fine.record"
	FineWaive               Permission = "fine.waive"
	ProcurementCreate       Permission = "procurement.create"
	ProcurementRead         Permission = "procurement.read"
	ProcurementReviewBranch Permission = "procurement.review_branch"
	ProcurementApproveDir   Permission = "procurement.approve_director"
	ProcurementApproveFin   Permission = "procurement.approve_finance"
	POManage                Permission = "po.manage"
	ReportRead              Permission = "report.read"
	ReportReadBranch        Permission = "report.read_branch"
	DashboardRead           Permission = "dashboard.read"
	SelfRead                Permission = "self.read"
)

var AllPermissions = []Permission{
	UserManage, SettingsManage, AuditRead, ImportManage, BranchManage, CatalogRead, CatalogWrite, CopyWrite,
	MemberRead, MemberWrite, LoanProcess, LoanRead, ReservationManage, FineRead, FineRecord, FineWaive,
	ProcurementCreate, ProcurementRead, ProcurementReviewBranch, ProcurementApproveDir, ProcurementApproveFin,
	POManage, ReportRead, ReportReadBranch, DashboardRead, SelfRead,
}

// Kode role sesuai seed.
const (
	RoleSystemAdmin     = "system_admin"
	RoleLibraryManager  = "library_manager"
	RoleLibrarian       = "librarian"
	RoleAdminStaff      = "admin_staff"
	RoleBranchManager   = "branch_manager"
	RoleLibraryDirector = "library_director"
	RoleFinanceDirector = "finance_director"
	RoleMember          = "member"
)

var AllRoles = []string{
	RoleSystemAdmin, RoleLibraryManager, RoleLibrarian, RoleAdminStaff,
	RoleBranchManager, RoleLibraryDirector, RoleFinanceDirector, RoleMember,
}
