package wallet

import (
	"encoding/json"
	"net/http"
	"test/pkg/api"
	"test/pkg/injector"
	"test/pkg/models/errs/net"
	"test/pkg/models/wallet"
	"test/pkg/utils"
	"test/tools/logging"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/google/uuid"
)

const (
	apiVer = "v1"
	prefix = ""
	name   = "wallet"
)

type Controller struct {
	api.BaseController
}

func NewWalletController() *Controller {
	logger := logging.WithModuleName("walletController")
	return &Controller{
		BaseController: *api.NewBaseController(logger, apiVer, prefix, name),
	}
}

func (c *Controller) Router() *chi.Mux {
	router := chi.NewRouter()
	router.Post("/wallet", utils.ErrorHandlerWrapper(c.doWallet))
	router.Get("/wallets/{Id}", utils.ErrorHandlerWrapper(c.getWallet))
	return router
}

// doWallet Совершение действия со счётом
func (c *Controller) doWallet(w http.ResponseWriter, r *http.Request) error {

	var request wallet.ChangeWalletRequest
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&request)
	if err != nil {
		return err
	}

	validateRes := utils.ValidateModel(request)
	if validateRes != nil {
		render.Status(r, validateRes.Status)
		render.JSON(w, r, validateRes)
		return nil
	}
	waletId, _ := uuid.Parse(request.WalletId)

	service := injector.Services().Wallet()
	res, err := service.ChangeWallet(waletId, request.Amount, request.OperationType)
	if err != nil {
		return err
	}
	render.JSON(w, r, res)
	render.Status(r, http.StatusOK)
	return err
}

// getWallet Получение счёта
func (c *Controller) getWallet(w http.ResponseWriter, r *http.Request) error {
	idStr := chi.URLParam(r, "Id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		validationErr := net.FromValidationError("Невалидный Id записи")
		render.Status(r, validationErr.Status)
		render.JSON(w, r, validationErr)
		return nil
	}
	service := injector.Services().Wallet()
	res, err := service.GetWallet(id.String())
	if err != nil {
		return err
	}
	render.JSON(w, r, res)
	render.Status(r, http.StatusOK)
	return nil
}
