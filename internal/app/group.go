package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"github.com/lib/pq"
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
)

// GroupCreateReq example
type GroupCreateReq struct {
	Name    string        `json:"name"`
	Code    string        `json:"code"`
	PageIDs pq.Int64Array `gorm:"type:int64[]" json:"page_ids"`
	System  bool          `json:"system"`
}

type GroupUpdateReq struct {
	Name    *string        `json:"name"`
	Code    *string        `json:"code"`
	PageIDs *pq.Int64Array `gorm:"type:int64[]" json:"page_ids"`
	System  *bool          `json:"system"`
}

// GroupCreate
// @Tags groups
// @Description group create
// @Param message body GroupCreateReq true "Create group req"
// @Accept  json
// @Produce  json
// @Success 200 {object} model.Group
// @Router /groups [post]
// @Security     ApiKeyAuth
func (m *Manager) GroupCreate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		groupCreateReq := &GroupCreateReq{}
		if err := json.NewDecoder(request.Body).Decode(groupCreateReq); err != nil {
			m.jsonResponseError(writer, errors.New("err create group"), http.StatusInternalServerError)
			return
		}

		group, err := m.groupRepo.Create(&model.Group{
			Name:    groupCreateReq.Name,
			Code:    groupCreateReq.Code,
			System:  groupCreateReq.System,
			PageIDs: groupCreateReq.PageIDs,
		})
		if err != nil {
			log.Errorf("err create group %v", err)
			m.jsonResponseError(writer, errors.New("err create group"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, group)
	}
}

func (m *Manager) GroupUpdate() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		groupID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		group, err := m.groupRepo.GetByID(groupID)
		if err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		req := &GroupUpdateReq{}
		if err := json.NewDecoder(request.Body).Decode(req); err != nil {
			m.jsonResponseError(writer, err, http.StatusBadRequest)
			return
		}

		fillUpdateGroupRequest(req, group)

		if err := m.groupRepo.Update(group); err != nil {
			m.jsonResponseError(writer, err, http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusCreated, group)
	}
}

// GroupList
// @Tags groups
// @Description group list
// @Produce  json
// @Success 200 {object} []model.Group
// @Router /groups [get]
// @Security     ApiKeyAuth
func (m *Manager) GroupList() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		group, err := m.groupRepo.List()
		if err != nil {
			log.Errorf("err get list %v", err)
			m.jsonResponseError(writer, errors.New("err get list group"), http.StatusInternalServerError)
			return
		}

		m.jsonResponse(writer, http.StatusOK, group)
	}
}

func fillUpdateGroupRequest(req *GroupUpdateReq, group *model.Group) {
	if req.Name != nil {
		group.Name = *req.Name
	}

	if req.Code != nil {
		group.Code = *req.Code
	}

	if req.System != nil {
		group.System = *req.System
	}

	if req.PageIDs != nil {
		group.PageIDs = *req.PageIDs
	}
}
