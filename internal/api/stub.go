// Package api binds the V1 contract to inert handlers. No authentication,
// provider access or persistence is performed until the implementation phase.
package api

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	"github.com/go-chi/chi/v5"
)

type requestIDKey struct{}

// Stub implements the complete strict contract with 501 responses.
type Stub struct{}

var _ gen.StrictServerInterface = Stub{}

// Register installs contract routes on the existing server router.
// The outer HTTP middleware supplies the random request ID and security headers.
func Register(r chi.Router) {
	errorHandler := func(w http.ResponseWriter, _ *http.Request, _ error) {
		writeError(w, http.StatusBadRequest, gen.ErrorCodeInvalidRequest)
	}
	handler := gen.NewStrictHandlerWithOptions(Stub{}, []gen.StrictMiddlewareFunc{
		func(next gen.StrictHandlerFunc, _ string) gen.StrictHandlerFunc {
			return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
				ctx = context.WithValue(ctx, requestIDKey{}, w.Header().Get("X-Request-ID"))
				return next(ctx, w, r, request)
			}
		},
	}, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: errorHandler,
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, _ error) {
			writeError(w, http.StatusInternalServerError, gen.ErrorCodeInternalError)
		},
	})
	gen.HandlerWithOptions(handler, gen.ChiServerOptions{BaseRouter: r, ErrorHandlerFunc: errorHandler})
}

// NotFound emits the same private error format for unmatched V1 routes.
func NotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, gen.ErrorCodeNotFound)
}

func writeError(w http.ResponseWriter, status int, code gen.ErrorCode) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(gen.Error{Code: code, RequestId: w.Header().Get("X-Request-ID")})
}

func notImplemented(ctx context.Context) gen.NotImplementedJSONResponse {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return gen.NotImplementedJSONResponse{
		Body:    gen.Error{Code: gen.ErrorCodeNotImplemented, RequestId: id},
		Headers: gen.NotImplementedResponseHeaders{CacheControl: "no-store", XRequestID: id},
	}
}

func (Stub) DeleteAccount(ctx context.Context, _ gen.DeleteAccountRequestObject) (gen.DeleteAccountResponseObject, error) {
	return gen.DeleteAccount501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) Login(ctx context.Context, _ gen.LoginRequestObject) (gen.LoginResponseObject, error) {
	return gen.Login501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) Logout(ctx context.Context, _ gen.LogoutRequestObject) (gen.LogoutResponseObject, error) {
	return gen.Logout501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) CreateExport(ctx context.Context, _ gen.CreateExportRequestObject) (gen.CreateExportResponseObject, error) {
	return gen.CreateExport501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) GetExport(ctx context.Context, _ gen.GetExportRequestObject) (gen.GetExportResponseObject, error) {
	return gen.GetExport501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) ListInstallations(ctx context.Context, _ gen.ListInstallationsRequestObject) (gen.ListInstallationsResponseObject, error) {
	return gen.ListInstallations501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) GetKpis(ctx context.Context, _ gen.GetKpisRequestObject) (gen.GetKpisResponseObject, error) {
	return gen.GetKpis501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) LiveEvents(ctx context.Context, _ gen.LiveEventsRequestObject) (gen.LiveEventsResponseObject, error) {
	return gen.LiveEvents501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) GetSeries(ctx context.Context, _ gen.GetSeriesRequestObject) (gen.GetSeriesResponseObject, error) {
	return gen.GetSeries501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) GetSettings(ctx context.Context, _ gen.GetSettingsRequestObject) (gen.GetSettingsResponseObject, error) {
	return gen.GetSettings501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) PutSettings(ctx context.Context, _ gen.PutSettingsRequestObject) (gen.PutSettingsResponseObject, error) {
	return gen.PutSettings501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) GetTariffs(ctx context.Context, _ gen.GetTariffsRequestObject) (gen.GetTariffsResponseObject, error) {
	return gen.GetTariffs501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) PutTariffs(ctx context.Context, _ gen.PutTariffsRequestObject) (gen.PutTariffsResponseObject, error) {
	return gen.PutTariffs501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) GetKpiDefinitions(ctx context.Context, _ gen.GetKpiDefinitionsRequestObject) (gen.GetKpiDefinitionsResponseObject, error) {
	return gen.GetKpiDefinitions501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) GetMe(ctx context.Context, _ gen.GetMeRequestObject) (gen.GetMeResponseObject, error) {
	return gen.GetMe501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) GetPreferences(ctx context.Context, _ gen.GetPreferencesRequestObject) (gen.GetPreferencesResponseObject, error) {
	return gen.GetPreferences501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) PutPreferences(ctx context.Context, _ gen.PutPreferencesRequestObject) (gen.PutPreferencesResponseObject, error) {
	return gen.PutPreferences501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) GetSyncConsent(ctx context.Context, _ gen.GetSyncConsentRequestObject) (gen.GetSyncConsentResponseObject, error) {
	return gen.GetSyncConsent501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) PutSyncConsent(ctx context.Context, _ gen.PutSyncConsentRequestObject) (gen.PutSyncConsentResponseObject, error) {
	return gen.PutSyncConsent501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) GetSyncStatus(ctx context.Context, _ gen.GetSyncStatusRequestObject) (gen.GetSyncStatusResponseObject, error) {
	return gen.GetSyncStatus501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}

func (Stub) RefreshLive(ctx context.Context, _ gen.RefreshLiveRequestObject) (gen.RefreshLiveResponseObject, error) {
	return gen.RefreshLive501JSONResponse{NotImplementedJSONResponse: notImplemented(ctx)}, nil
}
