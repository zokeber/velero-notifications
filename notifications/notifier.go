package notifications

import "errors"

type Notifier interface {
	Notify(status, message string) error
}

type MultiNotifier struct {
	notifiers []Notifier
}

func NewMultiNotifier(notifiers ...Notifier) *MultiNotifier {
	m := &MultiNotifier{}
	m.Add(notifiers...)
	return m
}

func (m *MultiNotifier) Add(notifiers ...Notifier) {
	for _, notifier := range notifiers {
		if notifier == nil {
			continue
		}

		m.notifiers = append(m.notifiers, notifier)
	}
}

func (m *MultiNotifier) Notify(status, message string) error {
	var errs []error

	for _, notifier := range m.notifiers {
		if err := notifier.Notify(status, message); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}
