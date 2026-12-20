package cfg

import (
	"container/list"
	"os"

	kitModuleTrace "github.com/webnice/kit/v5/module/trace"
)

// SignalSubscribe Подписка на системный сигнал.
//
// Подписчик идентифицируется полным именем функции. Повторная подписка той же функции на тот же сигнал запрещена
// и возвращает ошибку SignalAlreadySubscribedFunction. Список подписчиков защищён отдельным mutex.
func (cfg *impl) SignalSubscribe(sig os.Signal, fn SignalFn) (err error) {
	var (
		element      *list.Element
		item         SignalFn
		subscribers  *list.List
		key          string
		funcFullName string
	)

	// Проверка аргументов на ошибки разработчика.
	if sig == nil {
		err = cfg.Errors().SignalSubscribeUnsubscribeNilSignal.Bind()
		return
	}
	if fn == nil {
		err = cfg.Errors().SignalSubscribeUnsubscribeNilFunction.Bind()
		return
	}
	key = sig.String()
	funcFullName = getFuncFullName(fn)
	cfg.signalSubscribersMutex.Lock()
	defer cfg.signalSubscribersMutex.Unlock()
	if cfg.signalSubscribers == nil {
		cfg.signalSubscribers = make(map[string]*list.List)
	}
	if subscribers, _ = cfg.signalSubscribers[key]; subscribers == nil {
		subscribers = list.New()
		cfg.signalSubscribers[key] = subscribers
	}
	// Поиск подписчика среди существующих подписчиков данного сигнала.
	for element = subscribers.Front(); element != nil; element = element.Next() {
		item, _ = element.Value.(SignalFn)
		if item != nil && getFuncFullName(item) == funcFullName {
			err = cfg.Errors().SignalAlreadySubscribedFunction.Bind(key, funcFullName)
			return
		}
	}
	subscribers.PushBack(fn)

	return
}

// SignalUnsubscribe Отписка от системного сигнала.
//
// Удаляются все подписчики данного сигнала, чьё полное имя функции совпадает с именем fn. Если подписчик не найден,
// возвращается ошибка SignalSubscriptionNotFound. Операция потокобезопасна.
func (cfg *impl) SignalUnsubscribe(sig os.Signal, fn SignalFn) (err error) {
	var (
		element      *list.Element
		item         SignalFn
		subscribers  *list.List
		forDelete    []*list.Element
		key          string
		funcFullName string
		n            int
	)

	// Проверка аргументов на ошибки разработчика.
	if sig == nil {
		err = cfg.Errors().SignalSubscribeUnsubscribeNilSignal.Bind()
		return
	}
	if fn == nil {
		err = cfg.Errors().SignalSubscribeUnsubscribeNilFunction.Bind()
		return
	}
	key = sig.String()
	funcFullName = getFuncFullName(fn)
	cfg.signalSubscribersMutex.Lock()
	defer cfg.signalSubscribersMutex.Unlock()
	if subscribers = cfg.signalSubscribers[key]; subscribers == nil {
		err = cfg.Errors().SignalSubscriptionNotFound.Bind(key, funcFullName)
		return
	}
	// Поиск подписчика среди существующих подписчиков данного сигнала.
	for element = subscribers.Front(); element != nil; element = element.Next() {
		item, _ = element.Value.(SignalFn)
		if item != nil && getFuncFullName(item) == funcFullName {
			forDelete = append(forDelete, element)
		}
	}
	if len(forDelete) == 0 {
		err = cfg.Errors().SignalSubscriptionNotFound.Bind(key, funcFullName)
		return
	}
	// Удаление подписчика.
	for n = range forDelete {
		subscribers.Remove(forDelete[n])
	}
	if subscribers.Len() == 0 {
		delete(cfg.signalSubscribers, key)
	}

	return
}

// SignalHasSubscribers Возвращает истину, если на указанный системный сигнал есть хотя бы один подписчик.
func (cfg *impl) SignalHasSubscribers(sig os.Signal) (ret bool) {
	var subscribers *list.List
	if sig == nil {
		return
	}
	cfg.signalSubscribersMutex.RLock()
	subscribers = cfg.signalSubscribers[sig.String()]
	ret = subscribers != nil && subscribers.Len() > 0
	cfg.signalSubscribersMutex.RUnlock()

	return
}

// SignalNotify Асинхронная доставка системного сигнала всем его подписчикам.
//
// Список подписчиков копируется под блокировкой, вызов выполняется в отдельной горутине вне блокировки,
// чтобы обработчики могли выполнять подписку/отписку и длительные операции, не блокируя перехватчик сигналов ОС.
func (essence *gist) SignalNotify(sig os.Signal) {
	var (
		subscribers []SignalFn
		element     *list.Element
		listen      *list.List
	)
	if sig == nil {
		return
	}
	essence.parent.signalSubscribersMutex.RLock()
	if listen = essence.parent.signalSubscribers[sig.String()]; listen != nil {
		for element = listen.Front(); element != nil; element = element.Next() {
			if fn, ok := element.Value.(SignalFn); ok && fn != nil {
				subscribers = append(subscribers, fn)
			}
		}
	}
	essence.parent.signalSubscribersMutex.RUnlock()
	if len(subscribers) == 0 {
		return
	}
	go func() {
		var (
			err error
			n   int
		)
		for n = range subscribers {
			if err = essence.parent.signalSafeCallSubscriber(subscribers[n], sig); err != nil {
				if logger := essence.parent.Log(); logger != nil {
					logger.Error(err.Error())
				}
			}
		}
	}()
}

// Безопасный вызов функции подписчика системного сигнала с защитой от паники.
func (cfg *impl) signalSafeCallSubscriber(fn SignalFn, sig os.Signal) (err error) {
	defer func() {
		if e := recover(); e != nil {
			err = cfg.Errors().SignalSubscriptionPanicException.Bind(sig.String(), e, kitModuleTrace.StackShort())
		}
	}()
	fn(sig)

	return
}
