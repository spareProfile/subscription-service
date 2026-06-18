package handler

import (
	"net/http"

	"github.com/rs/zerolog"
)

// create godoc
//
//	@Summary		Создать подписку
//	@Description	Создаёт новую подписку. Поля start_date/end_date передаются в формате MM-YYYY.
//	@Tags			subscriptions
//	@Accept			json
//	@Produce		json
//	@Param			request	body		createSubscriptionRequest	true	"Данные подписки"
//	@Success		201		{object}	subscriptionResponse		"Подписка создана; URL ресурса в заголовке Location"
//	@Failure		400		{object}	responseError				"Ошибка валидации или некорректное тело запроса"
//	@Failure		415		{object}	responseError				"Content-Type не application/json"
//	@Failure		500		{object}	responseError				"Внутренняя ошибка сервера"
//	@Router			/subscriptions [post]
func (h *SubscriptionHandler) create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req createSubscriptionRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // ограничиваем размер тела запроса до 1 МБ
	if err := decodeJSON(r.Body, &req); err != nil {
		zerolog.Ctx(ctx).Debug().Err(err).Msg("failed to decode create subscription request")
		writeError(ctx, w, http.StatusBadRequest, "invalid request body")
		return
	}

	subscription, err := createRequestToModel(req)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}

	createdSubscription, err := h.subSvc.Create(r.Context(), subscription)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}

	resp := responseFromModel(createdSubscription)
	w.Header().Set("Location", "/subscriptions/"+resp.ID)
	writeJSON(ctx, w, http.StatusCreated, resp)

}

// getByID godoc
//
//	@Summary		Получить подписку по ID
//	@Tags			subscriptions
//	@Produce		json
//	@Param			id	path		string					true	"ID подписки (UUID)"
//	@Success		200	{object}	subscriptionResponse	"Найденная подписка"
//	@Failure		400	{object}	responseError			"Некорректный ID"
//	@Failure		404	{object}	responseError			"Подписка не найдена"
//	@Failure		500	{object}	responseError			"Внутренняя ошибка сервера"
//	@Router			/subscriptions/{id} [get]
func (h *SubscriptionHandler) getByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid := r.PathValue("id")

	subID, err := subIDFromStr(uid)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}
	subscription, err := h.subSvc.GetByID(r.Context(), subID)
	if err != nil {
		writeServiceError(r.Context(), w, err)
		return
	}

	resp := responseFromModel(subscription)
	writeJSON(ctx, w, http.StatusOK, resp)
}

// update godoc
//
//	@Summary		Обновить подписку
//	@Description	Полностью обновляет подписку по ID. Поля start_date/end_date в формате MM-YYYY.
//	@Tags			subscriptions
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"ID подписки (UUID)"
//	@Param			request	body		updateSubscriptionRequest	true	"Новые данные подписки"
//	@Success		200		{object}	subscriptionResponse		"Обновлённая подписка"
//	@Failure		400		{object}	responseError				"Ошибка валидации или некорректное тело запроса"
//	@Failure		404		{object}	responseError				"Подписка не найдена"
//	@Failure		415		{object}	responseError				"Content-Type не application/json"
//	@Failure		500		{object}	responseError				"Внутренняя ошибка сервера"
//	@Router			/subscriptions/{id} [put]
func (h *SubscriptionHandler) update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid := r.PathValue("id")

	var req updateSubscriptionRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // ограничиваем размер тела запроса до 1 МБ
	if err := decodeJSON(r.Body, &req); err != nil {
		zerolog.Ctx(ctx).Debug().Err(err).Msg("failed to decode update subscription request")
		writeError(ctx, w, http.StatusBadRequest, "invalid request body")
		return
	}

	subscription, err := updateRequestToModel(uid, req)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}

	updatedSubscription, err := h.subSvc.Update(r.Context(), subscription)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}

	resp := responseFromModel(updatedSubscription)
	writeJSON(ctx, w, http.StatusOK, resp)
}

// delete godoc
//
//	@Summary		Удалить подписку
//	@Tags			subscriptions
//	@Produce		json
//	@Param			id	path	string	true	"ID подписки (UUID)"
//	@Success		204	"Подписка удалена"
//	@Failure		400	{object}	responseError	"Некорректный ID"
//	@Failure		404	{object}	responseError	"Подписка не найдена"
//	@Failure		500	{object}	responseError	"Внутренняя ошибка сервера"
//	@Router			/subscriptions/{id} [delete]
func (h *SubscriptionHandler) delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid := r.PathValue("id")
	subID, err := subIDFromStr(uid)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}
	if err := h.subSvc.Delete(ctx, subID); err != nil {
		writeServiceError(ctx, w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// list godoc
//
//	@Summary		Список подписок
//	@Description	Возвращает страницу подписок с опциональной фильтрацией. page_size ограничивается сервером (по умолчанию 20, максимум 100).
//	@Tags			subscriptions
//	@Produce		json
//	@Param			user_id			query		string						false	"Фильтр по ID пользователя (UUID)"
//	@Param			service_name	query		string						false	"Фильтр по названию сервиса"
//	@Param			page			query		int							false	"Номер страницы (с 1)"	default(1)
//	@Param			page_size		query		int							false	"Размер страницы (1-100)"	default(20)
//	@Success		200				{object}	listSubscriptionResponse	"Страница подписок"
//	@Failure		400				{object}	responseError				"Некорректные параметры запроса"
//	@Failure		500				{object}	responseError				"Внутренняя ошибка сервера"
//	@Router			/subscriptions [get]
func (h *SubscriptionHandler) list(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()
	filter := listSubscriptionQuery{
		UserID:      q.Get("user_id"),
		ServiceName: q.Get("service_name"),
		Page:        q.Get("page"),
		PageSize:    q.Get("page_size"),
	}

	respFilter, err := listFilterFromQuery(filter)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}

	page, err := h.subSvc.List(r.Context(), respFilter)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}

	resp := responseFromPage(page)
	writeJSON(ctx, w, http.StatusOK, resp)
}

// calculateCost godoc
//
//	@Summary		Рассчитать суммарную стоимость подписок
//	@Description	Считает суммарную стоимость подписок за период [from; to] с опциональной фильтрацией. Даты в формате MM-YYYY.
//	@Tags			subscriptions
//	@Produce		json
//	@Param			from			query		string					true	"Начало периода (MM-YYYY)"
//	@Param			to				query		string					true	"Конец периода (MM-YYYY)"
//	@Param			user_id			query		string					false	"Фильтр по ID пользователя (UUID)"
//	@Param			service_name	query		string					false	"Фильтр по названию сервиса"
//	@Success		200				{object}	calculateCostResponse	"Суммарная стоимость и параметры расчёта"
//	@Failure		400				{object}	responseError			"Некорректные параметры запроса"
//	@Failure		500				{object}	responseError			"Внутренняя ошибка сервера"
//	@Router			/subscriptions/calculate-cost [get]
func (h *SubscriptionHandler) calculateCost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()
	filter := calculateCostQuery{
		UserID:      q.Get("user_id"),
		ServiceName: q.Get("service_name"),
		From:        q.Get("from"),
		To:          q.Get("to"),
	}

	respFilter, err := costFilterFromQuery(filter)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}

	cost, err := h.subSvc.CalculateCost(r.Context(), respFilter)
	if err != nil {
		writeServiceError(ctx, w, err)
		return
	}

	writeJSON(ctx, w, http.StatusOK, calculateCostResponse{
		Cost:        cost,
		UserID:      filter.UserID,
		ServiceName: filter.ServiceName,
		From:        filter.From,
		To:          filter.To,
	})
}
