package postgres

import "subscribe-service/internal/model"

const subscriptionColumns = "id, service_name, price, user_id, start_date, end_date, created_at"

/* выбран вариант без тегов тк сервис маленький и как-будто бы нет неободимости добвалять еще 1 структуру */

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSubscriptionRow(scanner rowScanner) (model.Subscription, error) {
	var s model.Subscription
	err := scanner.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate, &s.CreatedAt)
	if err != nil {
		return model.Subscription{}, err
	}
	return s, nil
}
