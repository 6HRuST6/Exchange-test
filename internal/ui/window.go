package ui 

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	//"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/data/binding"


"go.uber.org/zap"

"time"


	"fyne-test/internal/cbr"
	"fyne-test/internal/rates"



)

func BuildAndRun(log *zap.SugaredLogger) {

	// приложение 
	a := app.NewWithID("exchange-test")
	w := a.NewWindow("Курсы ЦБ РФ")
	w.Resize(fyne.NewSize(420, 260))
	w.CenterOnScreen()

//  биндинг
dateBind   := binding.NewString()
statusBind := binding.NewString()

usdBind := binding.NewFloat()
eurBind := binding.NewFloat()
rubBind := binding.NewFloat()

// начальные значения
_ = dateBind.Set("Дата: —")
_ = statusBind.Set("Готово")
_ = usdBind.Set(0)
_ = eurBind.Set(0)
_ = rubBind.Set(1)

//  заголовок 
title   := widget.NewLabelWithStyle("💰 Курсы валют по данным ЦБ РФ", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
dateLbl := widget.NewLabelWithData(dateBind) // <— дата теперь привязана к binding.String

// таблица  
grid := container.NewGridWithColumns(3,
    widget.NewLabelWithStyle("Валюта",  fyne.TextAlignLeading,  fyne.TextStyle{Bold: true}),
    widget.NewLabelWithStyle("Название", fyne.TextAlignLeading,  fyne.TextStyle{Bold: true}),
    widget.NewLabelWithStyle("Курс ₽",   fyne.TextAlignTrailing, fyne.TextStyle{Bold: true}),
)


addRateRow := func(sym, name string, b binding.Float) { // делаем через замыкание чтобы иметь доступ к grid
    grid.Add(widget.NewLabel(sym))
    grid.Add(widget.NewLabel(name))
   
    rateStr := binding.FloatToStringWithFormat(b, "%.2f") // если b.Set изменится в го рутине rateStr должен пересчитать строку
    r := widget.NewLabelWithData(rateStr)  
    r.Alignment = fyne.TextAlignTrailing
    grid.Add(r)
}

//строки: USD / EUR / RUB
addRateRow("$", "USD (Доллар США)",         usdBind)
addRateRow("€", "EUR (Евро)",               eurBind)
addRateRow("₽", "RUB (Российский рубль)",   rubBind)

//  кнопка 
status := widget.NewLabelWithData(statusBind) 
btn    := widget.NewButton("Обновить", nil)

refresh := func() { // обработчик нажатия кнопки

    _ = statusBind.Set("Обновление…")
    btn.Disable()  // Выключаем кнопку, чтобы пользователь не кликал повторно, пока идёт загрузка

    go func() { //фоновый поток
        vc, err := cbr.GetCBR(log)
        if err != nil {
           
            fyne.Do(func() {
                dialog.ShowError(err, w)
                _ = statusBind.Set("Ошибка")
                btn.Enable()  // Включаем кнопку, чтобы можно было попробовать еще раз 
            })
            return
        }
        rs := rates.ExtractRates(vc, log)
        log.Infow("новые курсы", "USD", rs.USD, "EUR", rs.EUR, "RUB", rs.RUB)

		//Обновляем биндинги
  
        _ = dateBind.Set("Дата: " + vc.Date)
        _ = usdBind.Set(rs.USD)
        _ = eurBind.Set(rs.EUR)
        _ = rubBind.Set(rs.RUB)
        _ = statusBind.Set("Обновлено")

        fyne.Do(func() { btn.Enable() })//Включить кнопку 
    }() // заканчиваем фон
}

btn = widget.NewButton("Обновить", func() { refresh() })

ticker := time.NewTicker(30 * time.Second)
done := make(chan struct{})

refresh() 

go func() {
    for {
        select {
        case <-ticker.C:
            refresh()
        case <-done:
            return
        }
    }
}()

w.SetOnClosed(func() {
    ticker.Stop()
    close(done)

})
// ===== компоновка окна =====
content := container.NewVBox(
    title,
    dateLbl,
    widget.NewSeparator(),
    grid,
    widget.NewSeparator(),
    container.NewHBox(layout.NewSpacer(), btn),
    widget.NewSeparator(),
    status,
)

w.SetContent(container.NewPadded(content))
w.ShowAndRun()  
}