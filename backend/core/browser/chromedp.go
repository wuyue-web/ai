package browser

import (
	"context"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

type BrowserEngine struct {
}

func (e *BrowserEngine) NewContext(ctx context.Context) (BrowserContext, error) {
	browserCtx, cancel := chromedp.NewContext(ctx)
	cctx, _ := context.WithCancel(browserCtx)

	return &chromeContext{
		ctx:    cctx,
		cancel: cancel,
	}, nil
}

func (e *BrowserEngine) Close() error {
	return nil
}

type BrowserContext interface {
	Navigate(ctx context.Context, url string) error
	Reload(ctx context.Context) error
	HTML(ctx context.Context) (string, error)
	WaitTimeout(d time.Duration)
	Close() error
	SendKeys(selector string, keys string) error
	Click(selector string) error
	GetURL() string
	GetTitle() (string, error)
	Screenshot(ctx context.Context) ([]byte, error)
	GetCookies() ([]*network.CookieParam, error)
	SetCookies(cookies []*network.CookieParam) error
	RunScript(ctx context.Context, script string) (string, error)
	SetProxy(proxy string) error
	SetUserAgent(ua string) error
	SetExtraHeaders(headers map[string]string) error
}

type chromeContext struct {
	ctx     context.Context
	cancel  context.CancelFunc
	url     string
	proxy   string
	headers map[string]string
}

func NewChromeDPEngine() *BrowserEngine {
	return &BrowserEngine{}
}

func (c *chromeContext) Navigate(ctx context.Context, url string) error {
	c.url = url
	return chromedp.Navigate(url).Do(c.ctx)
}

func (c *chromeContext) Reload(ctx context.Context) error {
	return chromedp.Reload().Do(c.ctx)
}

func (c *chromeContext) HTML(ctx context.Context) (string, error) {
	var html string
	err := chromedp.OuterHTML("html", &html).Do(c.ctx)
	return html, err
}

func (c *chromeContext) WaitTimeout(d time.Duration) {
	time.Sleep(d)
}

func (c *chromeContext) Close() error {
	c.cancel()
	return nil
}

func (c *chromeContext) SendKeys(selector string, keys string) error {
	return chromedp.SendKeys(selector, keys).Do(c.ctx)
}

func (c *chromeContext) Click(selector string) error {
	return chromedp.Click(selector).Do(c.ctx)
}

func (c *chromeContext) GetURL() string {
	return c.url
}

func (c *chromeContext) GetTitle() (string, error) {
	var title string
	err := chromedp.Title(&title).Do(c.ctx)
	return title, err
}

func (c *chromeContext) Screenshot(ctx context.Context) ([]byte, error) {
	var buf []byte
	err := chromedp.CaptureScreenshot(&buf).Do(c.ctx)
	return buf, err
}

func (c *chromeContext) GetCookies() ([]*network.CookieParam, error) {
	var cookies []*network.CookieParam
	err := chromedp.ActionFunc(func(ctx context.Context) error {
		result, err := network.GetCookies().Do(ctx)
		if err != nil {
			return err
		}
		for _, cookie := range result {
			cookies = append(cookies, &network.CookieParam{
				Name:     cookie.Name,
				Value:    cookie.Value,
				Domain:   cookie.Domain,
				Path:     cookie.Path,
				Secure:   cookie.Secure,
				HTTPOnly: cookie.HTTPOnly,
			})
		}
		return nil
	}).Do(c.ctx)
	return cookies, err
}

func (c *chromeContext) SetCookies(cookies []*network.CookieParam) error {
	return nil
}

func (c *chromeContext) RunScript(ctx context.Context, script string) (string, error) {
	var result string
	err := chromedp.Evaluate(script, &result).Do(c.ctx)
	return result, err
}

func (c *chromeContext) SetProxy(proxy string) error {
	c.proxy = proxy
	return nil
}

func (c *chromeContext) SetUserAgent(ua string) error {
	return nil
}

func (c *chromeContext) SetExtraHeaders(headers map[string]string) error {
	c.headers = headers
	return nil
}
