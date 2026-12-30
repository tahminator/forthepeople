package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type PackageHandler struct {
	packages *service.PackageService
}

func NewPackageHandler(packages *service.PackageService) *PackageHandler {
	return &PackageHandler{packages: packages}
}

type PackageEvent struct {
	Description string    `json:"description" doc:"Untrusted plain text from the carrier"`
	Location    string    `json:"location" doc:"Empty when the carrier gave none"`
	OccurredAt  time.Time `json:"occurredAt"`
}

type PackageStatus struct {
	Tracking    string         `json:"tracking" enum:"live,no_updates,not_configured,unsupported" doc:"live has a stage; no_updates means the carrier knows nothing about the number yet; not_configured means this server has no key for the carrier; unsupported means eml cannot ask this carrier"`
	Stage       *string        `json:"stage" enum:"label,transit,out,pickup,delivered,problem" doc:"Null unless tracking is live"`
	EstimatedOn *string        `json:"estimatedOn" format:"date" doc:"Expected delivery day where the package is going"`
	Events      []PackageEvent `json:"events" nullable:"false" doc:"Newest first"`
	CheckedAt   *time.Time     `json:"checkedAt" doc:"When the carrier was asked; null when it was not"`
}

type PackageStatusInput struct {
	Carrier string `path:"carrier" enum:"ups,usps,fedex,dhl,amazon,ontrac,post"`
	Number  string `path:"number" pattern:"^[A-Z0-9]{8,40}$"`
}

type PackageStatusOutput struct {
	Body PackageStatus
}

func newPackageEvent(event domain.PackageEvent) PackageEvent {
	return PackageEvent{Description: event.Description, Location: event.Location, OccurredAt: event.OccurredAt}
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func newPackageStatus(report domain.PackageReport) PackageStatus {
	status := PackageStatus{
		Tracking:    string(report.Tracking),
		Stage:       optional(string(report.Status.Stage)),
		EstimatedOn: optional(report.Status.EstimatedOn),
		Events:      httpkit.MapItems(report.Status.Events, newPackageEvent),
	}

	if !report.CheckedAt.IsZero() {
		status.CheckedAt = &report.CheckedAt
	}

	return status
}

func (h *PackageHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-package-status",
		Method:      http.MethodGet,
		Path:        "/packages/{carrier}/{number}",
		Summary:     "Where a package is now, asked from its carrier",
		Tags:        []string{"packages"},
		Security:    httpkit.CookieAuth,
	}, h.status)
}

func (h *PackageHandler) status(ctx context.Context, input *PackageStatusInput) (*PackageStatusOutput, error) {
	report, err := h.packages.Status(ctx, users.Current(ctx).ID, domain.PackageCarrier(input.Carrier), input.Number)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &PackageStatusOutput{Body: newPackageStatus(report)}, nil
}
