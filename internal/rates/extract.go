package rates

import (
"fyne-test/internal/cbr"
"go.uber.org/zap"
)



type Rates struct {
	USD float64
	EUR float64
	RUB float64
}

func ExtractRates(vc *cbr.ValCurs, log *zap.SugaredLogger) Rates {
	var r Rates
	for _, v := range vc.Valute {
		switch v.CharCode {
		case "USD":
			val, err := cbr.ParsCBRValue(v.Value)
			if err == nil  {
				r.USD = val / float64(v.Nominal)
				log.Infow("курс получен", "char", "USD", "nominal", v.Nominal, "raw", v.Value, "per1", r.USD)
			} else {
				log.Warnw("пропуск USD", "nominal", v.Nominal, "raw", v.Value, "error", err)
			}
		case "EUR":
			val, err := cbr.ParsCBRValue(v.Value)
			if err == nil {
				r.EUR = val / float64(v.Nominal)
				log.Infow("курс получен", "char", "EUR", "nominal", v.Nominal, "raw", v.Value, "per1", r.EUR)
			} else {
				log.Warnw("пропуск EUR", "nominal", v.Nominal, "raw", v.Value, "error", err)
			}
		}
	}
	r.RUB = 1.0
	return r
}

