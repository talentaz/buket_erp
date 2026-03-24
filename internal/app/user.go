package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/golang-jwt/jwt/v5"
	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gitlab.com/mgpapikyan/fsongo/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const tokenExpr = time.Hour * 24 * 365

type TokenRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	StoreID  int    `json:"store_id"`
}

type TokenResponse struct {
	Token   string       `json:"token"`
	User    *model.User  `json:"user"`
	StoreID int          `json:"store_id"`
	Pages   []model.Page `json:"pages"`
}

// GetToken
// @Tags auth
// @Description get token
// @Param message body TokenRequest true "get token"
// @Accept  json
// @Produce  json
// @Success 200 {object} TokenResponse
// @Router /auth [post]
func (m *Manager) GetToken() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		var TokenRequest *TokenRequest
		if err := json.NewDecoder(request.Body).Decode(&TokenRequest); err != nil {
			m.jsonResponseError(writer, errors.New("error json body"), http.StatusBadRequest)
			return
		}
		if err := validateTokenRequest(TokenRequest); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		user, err := m.userRepo.GetByLogin(TokenRequest.Login)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("error user not found"), http.StatusBadRequest)
			return
		}

		// get pages
		var pages []model.Page
		if user.Group != nil && len(user.Group.PageIDs) > 0 {
			// Fetch the pages based on the PageIDs
			pages, err = m.pageRepo.GetByIDs(user.Group.PageIDs) // Assuming List() fetches all pages
			if err != nil {
				log.Errorf("error getting list of pages: %v", err)
				m.jsonResponseError(writer, err, http.StatusNotFound)
				return
			}
		}
		if TokenRequest.Login != user.Login || !user.IsEqualPassword(TokenRequest.Password) {
			m.jsonResponseError(writer, errors.New("error json bad cred"), http.StatusBadRequest)
			return
		}

		// Create claims with RegisteredClaims for better security
		claims := jwt.MapClaims{
			"user": TokenRequest.Login,
			"exp":  time.Now().Add(tokenExpr).Unix(),
			"iat":  time.Now().Unix(),
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte(m.cfg.AppKey))
		if err != nil {
			m.jsonResponseError(writer, errors.New("error generate token"), http.StatusBadRequest)
			return
		}

		storeID := TokenRequest.StoreID
		if user.Group.Code != "admin" && storeID == 0 {
			m.jsonResponseError(writer, errors.New("current user cannot select 'All' store. Please choose a different store"), http.StatusBadRequest)
			return
		}

		m.jsonResponse(writer, http.StatusOK, &TokenResponse{
			Token:   tokenString,
			User:    user,
			StoreID: storeID,
			Pages:   pages,
		})
	}
}

type UserCreateReq struct {
	Login    string `json:"login"`
	Name     string `json:"name"`
	Password string `json:"password"`
	GroupID  int    `json:"group_id"`
}

// UserCreate
// @Tags users
// @Description user create
// @Param message body UserCreateReq true "Create user req"
// @Accept  json
// @Produce  json
// @Success 200 {object} model.User
// @Router /users [post]
// @Security     ApiKeyAuth
func (m *Manager) UserCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		createUserReq := &UserCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(createUserReq); err != nil {
			m.jsonResponseError(writer, errors.New("error create user"), http.StatusInternalServerError)
			return
		}
		if err := validateCreateUserRequest(createUserReq); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		pass, err := bcrypt.GenerateFromPassword([]byte(createUserReq.Password), bcrypt.DefaultCost)
		if err != nil {
			m.jsonResponseError(writer, errors.New("error create user code 1"), http.StatusInternalServerError)
			return
		}
		group, err := m.groupRepo.GetByID(createUserReq.GroupID)
		if err != nil {
			log.Errorf("Err get group %v", err)
			m.jsonResponseError(writer, errors.New("error create user code 11"), http.StatusInternalServerError)
			return
		}

		user := &model.User{
			Login:     createUserReq.Login,
			Name:      createUserReq.Name,
			Password:  string(pass),
			Active:    true,
			CreatedAt: time.Now(),
			GroupID:   group.ID,
		}

		if _, err := m.userRepo.Create(user); err != nil {
			log.Errorf("error create user %v", err)
			m.jsonResponseError(writer, errors.New("error create user code 2"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, user)
	}
}

// UserList
// @Tags users
// @Description user list
// @Param page path int true "page number"
// @Param page_limit path int true "page items limit"
// @Param group_id path string false "user group_id"
// @Produce  json
// @Success 200 {object} []model.User
// @Router /users [get]
// @Security     ApiKeyAuth
func (m *Manager) UserList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		page, _ := strconv.Atoi(request.URL.Query().Get("page"))
		pageLimit, _ := strconv.Atoi(request.URL.Query().Get("page_limit"))
		groupID, _ := strconv.Atoi(request.URL.Query().Get("group_id"))
		Search := request.URL.Query().Get("name_or_login")
		Active, _ := strconv.ParseBool(request.URL.Query().Get("active"))

		filter := &repository.UserListFilter{
			Page:  1,
			Limit: 50,
		}
		if page > 1 {
			filter.Page = page
		}
		if pageLimit >= 1 {
			filter.Limit = pageLimit
		}
		if groupID > 0 {
			filter.GroupID = groupID
		}
		if Search != "" {
			filter.Search = Search
		}
		if Active {
			filter.Active = Active
		}
		var orderBy []repository.OrderByCriteria
		orderByJSON := request.URL.Query().Get("order_by")

		if orderByJSON != "" {
			// Parse the JSON object
			var orderByMap map[string]string
			if err := json.Unmarshal([]byte(orderByJSON), &orderByMap); err != nil {
				log.Errorf("error parsing order_by JSON: %v", err)
				m.jsonResponseError(writer, errors.New("error parsing order_by JSON"), http.StatusBadRequest)
				return
			}

			// Convert the map to OrderByCriteria
			for field, orderType := range orderByMap {
				orderBy = append(orderBy, repository.OrderByCriteria{Field: field, Type: orderType})
			}
		}

		users, err := m.userRepo.List(filter, orderBy)
		if err != nil {
			log.Errorf("err get user list %v", err)
			m.jsonResponseError(writer, errors.New("err get list user"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, users)
	}
}

func validateCreateUserRequest(req *UserCreateReq) error {
	return validation.ValidateStruct(req,
		validation.Field(&req.Login, validation.Required),
		validation.Field(&req.Password, validation.Required),
	)
}

func validateTokenRequest(req *TokenRequest) error {
	return validation.ValidateStruct(req,
		// add name and phone
		validation.Field(&req.Login, validation.Required),
		validation.Field(&req.Password, validation.Required),
	)
}

type UserUpdateReq struct {
	Name         *string  `json:"name"`
	Login        *string  `json:"login"`
	Password     *string  `json:"password"`
	GroupID      *int     `json:"group_id"`
	Active       *bool    `json:"active"`
	UserSettings *string  `json:"user_setting"`
	UserSort     *string  `json:"user_sort"`
	UserFilter   *string  `json:"user_filter"`
	Coefficient  *float32 `json:"coefficient"`
	Transporting *int     `json:"transporting"`
}

// UserUpdate
// @Tags users
// @Description user update
// @Param id path int true "id"
// @Param message body UserUpdateReq true "Update user req"
// @Accept  json
// @Produce  json
// @Success 200 {object} model.User
// @Router /users/{id} [post]
// @Security     ApiKeyAuth
func (m *Manager) UserUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		userID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}

		req := &UserUpdateReq{}
		if errEncode := json.NewDecoder(request.Body).Decode(req); errEncode != nil {
			m.jsonResponseError(writer, errors.New("error update user"), http.StatusInternalServerError)
			return
		}

		oldUser, err := m.userRepo.GetByID(userID)
		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("error get user"), http.StatusInternalServerError)
			return
		}

		user, err := m.userRepo.GetByID(userID)
		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("error get user"), http.StatusInternalServerError)
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m.jsonResponseError(writer, errors.New("not found"), http.StatusNotFound)
			return
		}

		if errUpdate := m.fillUpdateUserRequest(user, req); errUpdate != nil {
			log.Errorf("err upd user %v", errUpdate)
			m.jsonResponseError(writer, errors.New("error update user"), http.StatusInternalServerError)
			return
		}

		if errUpdate := m.userRepo.Update(user); errUpdate != nil {
			log.Errorf("err upd user %v", errUpdate)
			m.jsonResponseError(writer, errors.New("error update user"), http.StatusInternalServerError)
			return
		}

		newUser, err := m.userRepo.GetUser(userID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.jsonResponseError(writer, errors.New("error user not found"), http.StatusNotFound)
				return
			}

			log.Errorf("err get user %v", err)
			m.jsonResponseError(writer, errors.New("error get user"), http.StatusInternalServerError)
			return
		}

		currentUser, errGetUser := m.currentUser(request)
		if errGetUser != nil {
			log.Error(errGetUser)
			m.jsonResponseError(writer, errors.New("internal err "), http.StatusInternalServerError)
			return
		}

		err = m.userHistory(oldUser, newUser, currentUser.ID, req.Password)
		if err != nil {
			m.jsonResponseError(writer, errors.New("error creating history"), http.StatusInternalServerError)
		}

		m.jsonResponse(writer, http.StatusCreated, user)
	}
}

func (m *Manager) fillUpdateUserRequest(user *model.User, req *UserUpdateReq) error {
	if req.Name != nil {
		user.Name = *req.Name
	}

	if req.Login != nil {
		user.Login = *req.Login
	}

	if req.GroupID != nil {
		group, err := m.groupRepo.GetByID(*req.GroupID)
		if err != nil {
			return errors.New("error create user code 11")
		}
		user.GroupID = group.ID
		user.Group = group
	}

	if req.Password != nil {
		pass, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return errors.New("error create user code 1")
		}
		user.Password = string(pass)
	}

	if req.Active != nil {
		user.Active = *req.Active
	}

	if req.UserSettings != nil {
		user.UserSettings = *req.UserSettings
	}

	if req.UserSort != nil {
		user.UserSort = *req.UserSort
	}

	if req.UserFilter != nil {
		user.UserFilter = *req.UserFilter
	}

	if req.Coefficient != nil {
		user.Coefficient = *req.Coefficient
	}

	if req.Transporting != nil {
		user.Transporting = *req.Transporting
	}

	return nil
}

func (m *Manager) UserGet() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

		users, err := m.userRepo.GetUsers()
		if err != nil {
			log.Errorf("err get user list %v", err)
			m.jsonResponseError(writer, errors.New("err get list user"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, users)
	}
}
func (m *Manager) UserGetByID() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		userID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, errors.New("invalid id value "), http.StatusBadRequest)
			return
		}
		user, err := m.userRepo.GetUser(userID)
		if err != nil {
			log.Errorf("err get user by id %v", err)
			m.jsonResponseError(writer, errors.New("err get user by id"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, user)
	}
}

func (m *Manager) userHistory(oldUser *model.User, newUser *model.User, updatedID int, password *string) error {
	changeHistory := model.ChangeHistory{
		ChangeContents: "",
		BizID:          newUser.ID,
		Type:           "users",
		UpdatedBy:      updatedID,
		UpdatedAt:      time.Now(),
	}

	if oldUser.Name != newUser.Name {
		changeHistory.ChangeContents += fmt.Sprintf("Name (%v to %v), ", oldUser.Name, newUser.Name)
	}

	if oldUser.Login != newUser.Login {
		changeHistory.ChangeContents += fmt.Sprintf("Login (%v to %v), ", oldUser.Login, newUser.Login)
	}

	if password != nil && oldUser.Password != newUser.Password {
		changeHistory.ChangeContents += fmt.Sprintf("Password changed to %v ", *password)
	}

	if oldUser.Group.Name != newUser.Group.Name {
		changeHistory.ChangeContents += fmt.Sprintf("Group Name (%v to %v), ", oldUser.Group.Name, newUser.Group.Name)
	}

	if oldUser.Active != newUser.Active {
		changeHistory.ChangeContents += fmt.Sprintf("Active (%v to %v), ", oldUser.Active, newUser.Active)
	}

	if changeHistory.ChangeContents != "" {
		err := m.historyRepo.CreateChangeHistory(&changeHistory)
		if err != nil {
			return err // Return the error
		}
	}

	return nil // Return nil if no errors occurred
}
