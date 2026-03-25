package toutiao

import (
	"time"

	"github.com/go-rod/rod"
	log "github.com/sirupsen/logrus"
)

// NavigateAndWait 导航到 URL 并等待页面加载
func NavigateAndWait(page *rod.Page, url string, timeout time.Duration) error {
	if err := page.Navigate(url); err != nil {
		return err
	}
	return page.Timeout(timeout).WaitLoad()
}

// TryElement 尝试多个选择器找到元素
func TryElement(page *rod.Page, selectors []string, timeout time.Duration) (*rod.Element, error) {
	for _, sel := range selectors {
		el, err := page.Timeout(timeout).Element(sel)
		if err == nil && el != nil {
			log.Debugf("Found element using selector: %s", sel)
			return el, nil
		}
	}
	return nil, nil
}
