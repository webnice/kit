package cfg

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	kitModuleAns "github.com/webnice/kit/v5/module/ans"
	kitModuleBus "github.com/webnice/kit/v5/module/bus"
	kitModuleLog "github.com/webnice/kit/v5/module/log"
	kitModuleServer "github.com/webnice/kit/v5/module/server"
	kitTypes "github.com/webnice/kit/v5/types"
)

// Тестовый сегмент конфигурации для проверки перечитывания.
type reloadTestSegment struct {
	Value string `yaml:"Value"`
}

var (
	reloadTestCalled       atomic.Int32
	reloadTestSecondCalled atomic.Int32
)

func testReloadCallbackCount() {
	reloadTestCalled.Add(1)
}

func testReloadCallbackPanic() {
	panic("тестовая паника callback")
}

func testReloadCallbackSecond() {
	reloadTestSecondCalled.Add(1)
}

func newReloadTestConfig(fileName string) (*impl, *gist) {
	var obj *impl
	obj = &impl{
		bootstrapConfiguration: &kitTypes.BootstrapConfiguration{ConfigFile: fileName},
		loadableConfiguration:  &kitTypes.BootstrapConfiguration{},
		conf:                   &mainConfiguration{Items: make([]*configurationItem, 0, 2)},
	}
	obj.rawWriter = newSyncWriter(obj)
	obj.bus = kitModuleBus.New(0, 0, false)
	obj.version, obj.essence = newVersion(obj), newEssence(obj)
	obj.rec, obj.logger = newRecorder(obj), kitModuleLog.New(obj.rawWriter, obj.bus)
	obj.srv = kitModuleServer.New(obj.rec)
	obj.ans = kitModuleAns.New(obj.rec)
	return obj, obj.essence.(*gist)
}

func TestConfigurationReload(t *testing.T) {
	const (
		tplUnexpected   = "Неожиданная ошибка: %v."
		errCallbackCnt  = "Callback изменённого сегмента вызван %d раз, ожидалось %d."
		errValue        = "Значение сегмента %q, ожидалось %q."
		errBadYAML      = "Перечитывание битого YAML не вернуло ошибку."
		errValueChanged = "Значение сегмента или счётчик callback изменились после ошибки разбора YAML."
		errNoFile       = "Перечитывание без заданного файла не вернуло ошибку."
		yamlV1          = "Value: first\n"
		yamlV2          = "Value: second\n"
		yamlV2Same      = "Value: second\n"
		yamlBroken      = "Value: [unclosed\n"
	)
	var (
		dir      = t.TempDir()
		mainFile = filepath.Join(dir, "main.yml")
		seg      = new(reloadTestSegment)
		obj      *impl
		ess      *gist
		err      error
	)
	reloadTestCalled.Store(0)
	if err = os.WriteFile(mainFile, []byte(yamlV1), 0600); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	obj, ess = newReloadTestConfig(mainFile)
	if !ess.ConfigurationRegistration(seg, testReloadCallbackCount) {
		t.Fatalf(tplUnexpected, ess.IsError())
	}
	// Первичная загрузка значения из файла в пустой сегмент является изменением.
	if err = ess.ConfigurationReload(); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if reloadTestCalled.Load() != 1 || seg.Value != "first" {
		t.Fatalf(errCallbackCnt, reloadTestCalled.Load(), 1)
	}
	// Повторное чтение тех же данных не меняет сегмент: callback не вызывается.
	if err = ess.ConfigurationReload(); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if reloadTestCalled.Load() != 1 {
		t.Fatalf(errCallbackCnt, reloadTestCalled.Load(), 1)
	}
	// Изменение значения вызывает callback ещё один раз.
	if err = os.WriteFile(mainFile, []byte(yamlV2), 0600); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if err = ess.ConfigurationReload(); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if reloadTestCalled.Load() != 2 {
		t.Fatalf(errCallbackCnt, reloadTestCalled.Load(), 2)
	}
	if seg.Value != "second" {
		t.Fatalf(errValue, seg.Value, "second")
	}
	// Повторное чтение без изменений не вызывает callback.
	if err = os.WriteFile(mainFile, []byte(yamlV2Same), 0600); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if err = ess.ConfigurationReload(); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if reloadTestCalled.Load() != 2 {
		t.Fatalf(errCallbackCnt, reloadTestCalled.Load(), 2)
	}
	// Битый YAML: ошибка возвращается, старое значение и счётчик callback сохраняются.
	if err = os.WriteFile(mainFile, []byte(yamlBroken), 0600); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if err = ess.ConfigurationReload(); err == nil {
		t.Fatal(errBadYAML)
	}
	if seg.Value != "second" || reloadTestCalled.Load() != 2 {
		t.Fatal(errValueChanged)
	}
	// Пустой путь к файлу конфигурации.
	obj.bootstrapConfiguration.ConfigFile = ""
	if err = ess.ConfigurationReload(); err == nil {
		t.Fatal(errNoFile)
	}
}

func TestConfigurationReloadCallbackPanic(t *testing.T) {
	const (
		tplUnexpected = "Неожиданная ошибка: %v."
		errWantErr    = "Ожидалась ошибка от паники callback."
		errNextLost   = "Паника первого callback помешала вызову второго."
		yamlV1        = "Value: first\n"
		yamlV2        = "Value: second\n"
	)
	var (
		file = filepath.Join(t.TempDir(), "cfg.yml")
		seg  = new(reloadTestSegment)
		ess  *gist
		err  error
	)
	reloadTestSecondCalled.Store(0)
	if err = os.WriteFile(file, []byte(yamlV1), 0600); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	_, ess = newReloadTestConfig(file)
	if !ess.ConfigurationRegistration(seg) {
		t.Fatalf(tplUnexpected, ess.IsError())
	}
	if err = ess.ConfigurationCallbackSubscribe(seg, testReloadCallbackPanic); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if err = ess.ConfigurationCallbackSubscribe(seg, testReloadCallbackSecond); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if err = os.WriteFile(file, []byte(yamlV2), 0600); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if err = ess.ConfigurationReload(); err == nil {
		t.Fatal(errWantErr)
	}
	if reloadTestSecondCalled.Load() != 1 {
		t.Fatal(errNextLost)
	}
}
