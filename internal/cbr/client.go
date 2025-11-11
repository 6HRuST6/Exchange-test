package cbr


import ("net/http"
"time"
"io"
"encoding/xml"
"golang.org/x/net/html/charset"
"go.uber.org/zap"
"fmt"
)



// скачиваем xml cbr , возвращаем стуртуру ValCurs 
// логируем , не забываем логироать 
func GetCBR(log *zap.SugaredLogger) (*ValCurs, error) {

	client := &http.Client{Timeout: 10 * time.Second} // в случае чего прерываем запрос после 10 сек

log.Infow("HTTP GET", "url:", url, "timeout", client.Timeout.String())

resp,err := client.Get(url) // вернет структуру Response 

// type Response struct {
//     Status     string // строка статуса, например "200 OK"
//     StatusCode int    // числовой код, например 200
//     Proto      string // строка протокола, например "HTTP/1.1"
//     ProtoMajor int    // версия протокола, основная часть (1)
//     ProtoMinor int    // версия протокола, минорная часть (1)

//     Header Header // заголовки HTTP-ответа (map[string][]string)

//     Body io.ReadCloser // тело ответа; нужно закрывать вручную (defer resp.Body.Close())

//     ContentLength int64 // длина тела, если известна, или -1
//     TransferEncoding []string // список кодировок передачи (например ["chunked"])
//     Close bool // true, если соединение будет закрыто после ответа (Connection: close)
//     Uncompressed bool // true, если тело было декомпрессировано Transport’ом

//     Trailer Header // заголовки, идущие после тела (chunked responses)

//     Request *Request // ссылка на исходный запрос (удобно для отладки)

//     TLS *tls.ConnectionState // сведения о TLS-соединении (если HTTPS)
// }


if err != nil {
	log.Errorw("запрос к не удался", "err", err)
		return nil, fmt.Errorf("запрос к ЦБ РФ: %w", err)
}

defer resp.Body.Close()

if resp.StatusCode != http.StatusOK {  // обработка неуспешного статуса
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512)) // устанавливаем лимит чтения ответа 
		log.Errorw("неожиданный статус ответа ЦБ РФ",
			"status", resp.Status,
			"body.head", string(body),
		)
		return nil, fmt.Errorf("ЦБ РФ вернул %s: %s", resp.Status, string(body))
	}

 // декодер с CharsetReader, чтобы понимать windows-1251
    dec := xml.NewDecoder(resp.Body)
    dec.CharsetReader = charset.NewReaderLabel

// data, err := io.ReadAll(resp.Body) // resp.Body -> смотрим структуру Response 
// 	if err != nil {
// 		log.Errorw("ошибка чтения тела ответа", "err", err)
// 		return nil, fmt.Errorf("чтение ответа ЦБ РФ: %w", err)
// 	}

var vc ValCurs
	if err := dec.Decode(&vc); err != nil { // записываем в структуру ValCurs по ссылке 
		log.Errorw("ошибка парсинга XML", "error", err)
		return nil, fmt.Errorf("парсинг XML ЦБ РФ: %w", err)
	}

log.Infow("получены данные ", "date", vc.Date, )
	return &vc, nil
}

