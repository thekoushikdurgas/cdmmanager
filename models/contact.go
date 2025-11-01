package models

import (
	"context"
	"time"

	"github.com/uptrace/bun"
)

type Contact struct {
	bun.BaseModel `bun:"table:contacts"`

	// Primary Key
	ID int64 `bun:"id,pk,autoincrement" json:"id"`

	// Personal Information
	FullName  string `bun:"full_name,notnull" json:"full_name"`
	FirstName string `bun:"first_name,notnull" json:"first_name"`
	LastName  string `bun:"last_name,notnull" json:"last_name"`
	Title     string `bun:"title,default:''" json:"title"`
	Email     string `bun:"email,notnull" json:"email"`
	Phone     string `bun:"phone,default:''" json:"phone"`
	Seniority string `bun:"seniority,default:''" json:"seniority"`
	Departments string `bun:"departments,default:''" json:"departments"`

	// Company Information
	Company           string `bun:"company,default:''" json:"company"`
	Industry          string `bun:"industry,default:''" json:"industry"`
	CompanySize       string `bun:"company_size,default:''" json:"company_size"`
	CompanyAddress    string `bun:"company_address,default:''" json:"company_address"`
	Website           string `bun:"website,default:''" json:"website"`
	EmployeesCount    *int   `bun:"employees_count" json:"employees_count,omitempty"`
	AnnualRevenue     *int   `bun:"annual_revenue" json:"annual_revenue,omitempty"`
	TotalFunding      *int   `bun:"total_funding" json:"total_funding,omitempty"`
	LatestFundingAmount *int `bun:"latest_funding_amount" json:"latest_funding_amount,omitempty"`
	CompanyCity       string `bun:"company_city,default:''" json:"company_city"`
	CompanyState      string `bun:"company_state,default:''" json:"company_state"`
	CompanyCountry    string `bun:"company_country,default:''" json:"company_country"`
	CompanyPhone      string `bun:"company_phone,default:''" json:"company_phone"`

	// Location Information
	City       string `bun:"city,default:''" json:"city"`
	State      string `bun:"state,default:''" json:"state"`
	Country    string `bun:"country,default:''" json:"country"`
	PostalCode string `bun:"postal_code,default:''" json:"postal_code"`

	// Additional Information
	Keywords      string `bun:"keywords,default:''" json:"keywords"`
	Technologies  string `bun:"technologies,default:''" json:"technologies"`
	EmailStatus   string `bun:"email_status,default:''" json:"email_status"`
	Stage         string `bun:"stage,default:''" json:"stage"`

	// Social Media Links
	Linkedin          string `bun:"linkedin,default:''" json:"linkedin"`
	PersonLinkedinURL string `bun:"person_linkedin_url,default:''" json:"person_linkedin_url"`
	CompanyLinkedinURL string `bun:"company_linkedin_url,default:''" json:"company_linkedin_url"`
	FacebookURL       string `bun:"facebook_url,default:''" json:"facebook_url"`
	Facebook          string `bun:"facebook,default:''" json:"facebook"`
	TwitterURL        string `bun:"twitter_url,default:''" json:"twitter_url"`
	Twitter           string `bun:"twitter,default:''" json:"twitter"`

	// Notes and Tags
	Notes string `bun:"notes,default:''" json:"notes"`
	Tags  string `bun:"tags,default:''" json:"tags"`

	// Status and Metadata
	Status   string    `bun:"status,default:'active'" json:"status"`
	IsActive bool      `bun:"is_active,default:true" json:"is_active"`
	UserID   *string   `bun:"user_id" json:"user_id,omitempty"`
	CreatedAt time.Time `bun:"created_at,default:current_timestamp" json:"created_at"`
	UpdatedAt time.Time `bun:"updated_at,default:current_timestamp" json:"updated_at"`
}

type ContactsRepo interface {
	Create(ctx context.Context, contact *Contact) error
	GetByID(ctx context.Context, id int64) (*Contact, error)
	GetByEmail(ctx context.Context, email string) (*Contact, error)
	GetAll(ctx context.Context, page, limit int) ([]*Contact, int, error)
	Update(ctx context.Context, contact *Contact) error
	Delete(ctx context.Context, id int64) error
	Search(ctx context.Context, query string, page, limit int) ([]*Contact, int, error)
	GetByUserID(ctx context.Context, userID string, page, limit int) ([]*Contact, int, error)
}

type StructContactsRepo struct {
	DB *bun.DB
}

func NewContactsRepo(db *bun.DB) ContactsRepo {
	return &StructContactsRepo{
		DB: db,
	}
}

func (repo *StructContactsRepo) Create(ctx context.Context, contact *Contact) error {
	now := time.Now()
	contact.CreatedAt = now
	contact.UpdatedAt = now
	contact.Status = "active"
	contact.IsActive = true
	_, err := repo.DB.NewInsert().Model(contact).Exec(ctx)
	return err
}

func (repo *StructContactsRepo) GetByID(ctx context.Context, id int64) (*Contact, error) {
	contact := &Contact{}
	err := repo.DB.NewSelect().Model(contact).Where("id = ?", id).Scan(ctx)
	return contact, err
}

func (repo *StructContactsRepo) GetByEmail(ctx context.Context, email string) (*Contact, error) {
	contact := &Contact{}
	err := repo.DB.NewSelect().Model(contact).Where("email = ?", email).Scan(ctx)
	return contact, err
}

func (repo *StructContactsRepo) GetAll(ctx context.Context, page, limit int) ([]*Contact, int, error) {
	var contacts []*Contact
	var total int

	offset := (page - 1) * limit

	countQuery := repo.DB.NewSelect().Model((*Contact)(nil))
	total, err := countQuery.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	err = repo.DB.NewSelect().
		Model(&contacts).
		Where("is_active = ?", true).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(ctx)

	return contacts, total, err
}

func (repo *StructContactsRepo) Update(ctx context.Context, contact *Contact) error {
	contact.UpdatedAt = time.Now()
	_, err := repo.DB.NewUpdate().Model(contact).WherePK().Exec(ctx)
	return err
}

func (repo *StructContactsRepo) Delete(ctx context.Context, id int64) error {
	_, err := repo.DB.NewDelete().Model((*Contact)(nil)).Where("id = ?", id).Exec(ctx)
	return err
}

func (repo *StructContactsRepo) Search(ctx context.Context, query string, page, limit int) ([]*Contact, int, error) {
	var contacts []*Contact
	var total int

	offset := (page - 1) * limit
	searchTerm := "%" + query + "%"

	countQuery := repo.DB.NewSelect().Model((*Contact)(nil)).
		Where("is_active = ?", true).
		WhereGroup("AND", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.
				WhereOr("full_name ILIKE ?", searchTerm).
				WhereOr("email ILIKE ?", searchTerm).
				WhereOr("company ILIKE ?", searchTerm).
				WhereOr("phone ILIKE ?", searchTerm)
		})

	total, err := countQuery.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	err = repo.DB.NewSelect().
		Model(&contacts).
		Where("is_active = ?", true).
		WhereGroup("AND", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.
				WhereOr("full_name ILIKE ?", searchTerm).
				WhereOr("email ILIKE ?", searchTerm).
				WhereOr("company ILIKE ?", searchTerm).
				WhereOr("phone ILIKE ?", searchTerm)
		}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(ctx)

	return contacts, total, err
}

func (repo *StructContactsRepo) GetByUserID(ctx context.Context, userID string, page, limit int) ([]*Contact, int, error) {
	var contacts []*Contact
	var total int

	offset := (page - 1) * limit

	countQuery := repo.DB.NewSelect().Model((*Contact)(nil)).
		Where("user_id = ?", userID).
		Where("is_active = ?", true)

	total, err := countQuery.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	err = repo.DB.NewSelect().
		Model(&contacts).
		Where("user_id = ?", userID).
		Where("is_active = ?", true).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(ctx)

	return contacts, total, err
}

