package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"webform/internal/websites"

	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
)

type Manager struct {
	mu       sync.Mutex
	sessions map[int64]session
}

type session struct {
	ctx         context.Context
	cancel      context.CancelFunc
	cancelAlloc context.CancelFunc
}

func NewManager() *Manager {
	return &Manager{sessions: make(map[int64]session)}
}

func (m *Manager) Open(profileID int64, profileDirectory, startURL string) error {
	if profileID < 1 {
		return fmt.Errorf("browser profile is required")
	}
	if strings.TrimSpace(profileDirectory) == "" {
		return fmt.Errorf("browser profile directory is not configured")
	}
	if strings.TrimSpace(startURL) == "" {
		return fmt.Errorf("website URL is required")
	}
	if err := os.MkdirAll(filepath.Clean(profileDirectory), 0o700); err != nil {
		return fmt.Errorf("create browser profile directory: %w", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if existing, ok := m.sessions[profileID]; ok {
		if err := chromedp.Do(existing.ctx, chromedp.Navigate(startURL)); err != nil {
			return fmt.Errorf("navigate browser to website: %w", err)
		}
		return nil
	}

	options := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	options = append(options,
		chromedp.UserDataDir(profileDirectory),
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.Flag("headless", false),
	)
	allocatorContext, cancelAllocator := chromedp.NewExecAllocator(context.Background(), options...)
	browserContext, cancelBrowser := chromedp.NewContext(allocatorContext)
	if err := chromedp.Do(browserContext, chromedp.Navigate(startURL)); err != nil {
		cancelBrowser()
		cancelAllocator()
		return fmt.Errorf("launch Chrome: %w", err)
	}
	m.sessions[profileID] = session{
		ctx:         browserContext,
		cancel:      cancelBrowser,
		cancelAlloc: cancelAllocator,
	}
	return nil
}

// OpenRemote attaches to an existing Chrome tab matching its exact URL or title.
func (m *Manager) OpenRemote(profileID int64, debuggingAddress, targetURLOrTitle string) error {
	if profileID < 1 {
		return fmt.Errorf("browser profile is required")
	}
	if strings.TrimSpace(debuggingAddress) == "" {
		return fmt.Errorf("Chrome debugging address is required")
	}
	if strings.TrimSpace(targetURLOrTitle) == "" {
		return fmt.Errorf("target URL or title is required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sessions[profileID]; ok {
		return fmt.Errorf("browser profile already has an open manager session")
	}

	allocatorContext, cancelAllocator := remote.NewAllocator(context.Background(), strings.TrimSpace(debuggingAddress))
	browserContext, cancelBrowser := chromedp.NewContext(allocatorContext)
	targetsContext, cancelTargetsTimeout := context.WithTimeout(browserContext, 15*time.Second)
	targets, err := chromedp.Targets(targetsContext)
	cancelTargetsTimeout()
	if err != nil {
		cancelBrowser()
		cancelAllocator()
		return fmt.Errorf("list remote Chrome tabs: %w", err)
	}
	matchingTarget, err := findTarget(targets, strings.TrimSpace(targetURLOrTitle))
	if err != nil {
		cancelBrowser()
		cancelAllocator()
		return err
	}

	attachedContext, cancelAttached := chromedp.NewContext(
		browserContext,
		chromedp.WithTargetID(matchingTarget.TargetID),
		chromedp.WithDetachOnCancel(),
	)
	attachContext, cancelAttachTimeout := context.WithTimeout(attachedContext, 15*time.Second)
	_, err = chromedp.Run(attachContext, chromedp.Title())
	cancelAttachTimeout()
	if err != nil {
		cancelAttached()
		cancelBrowser()
		cancelAllocator()
		return fmt.Errorf("attach to remote Chrome tab: %w", err)
	}

	cancelSession := func() {
		cancelAttached()
		cancelBrowser()
	}
	m.sessions[profileID] = session{
		ctx:         attachedContext,
		cancel:      cancelSession,
		cancelAlloc: cancelAllocator,
	}
	return nil
}

func findTarget(targets []*target.Info, match string) (*target.Info, error) {
	var urlMatches, titleMatches []*target.Info
	for _, candidate := range targets {
		if candidate.Type != "page" {
			continue
		}
		if candidate.URL == match {
			urlMatches = append(urlMatches, candidate)
		}
		if candidate.Title == match {
			titleMatches = append(titleMatches, candidate)
		}
	}
	if len(urlMatches) == 1 {
		return urlMatches[0], nil
	}
	if len(urlMatches) > 1 {
		return nil, fmt.Errorf("multiple remote Chrome tabs match URL %q", match)
	}
	if len(titleMatches) == 1 {
		return titleMatches[0], nil
	}
	if len(titleMatches) > 1 {
		return nil, fmt.Errorf("multiple remote Chrome tabs match title %q", match)
	}
	return nil, fmt.Errorf("no remote Chrome tab matches URL or title %q", match)
}

func (m *Manager) Fill(profileID int64, mappings []websites.FieldMapping, record map[string]interface{}) error {
	prepared, err := prepareMappings(mappings, record)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	browserSession, ok := m.sessions[profileID]
	if !ok {
		return fmt.Errorf("open this website in Chrome before filling a record")
	}

	ctx, cancel := context.WithTimeout(browserSession.ctx, 45*time.Second)
	defer cancel()
	for _, mapping := range prepared {
		if err := fillMapping(ctx, mapping); err != nil {
			return fmt.Errorf("fill selector %q: %w", mapping.selector, err)
		}
	}
	return nil
}

func (m *Manager) Click(profileID int64, selector string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	browserSession, ok := m.sessions[profileID]
	if !ok {
		return fmt.Errorf("open this website in Chrome before continuing the workflow")
	}
	ctx, cancel := context.WithTimeout(browserSession.ctx, 45*time.Second)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Click(selector)); err != nil {
		return fmt.Errorf("click submit selector %q: %w", selector, err)
	}
	return nil
}

func (m *Manager) WaitVisible(profileID int64, selector string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	browserSession, ok := m.sessions[profileID]
	if !ok {
		return fmt.Errorf("open this website in Chrome before continuing the workflow")
	}
	ctx, cancel := context.WithTimeout(browserSession.ctx, 45*time.Second)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.WaitVisible(selector)); err != nil {
		return fmt.Errorf("wait for next form selector %q: %w", selector, err)
	}
	return nil
}

func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for profileID, browserSession := range m.sessions {
		browserSession.cancel()
		browserSession.cancelAlloc()
		delete(m.sessions, profileID)
	}
}

type preparedMapping struct {
	selector string
	target   string
	value    string
}

func prepareMappings(mappings []websites.FieldMapping, record map[string]interface{}) ([]preparedMapping, error) {
	prepared := make([]preparedMapping, 0, len(mappings))
	for _, mapping := range mappings {
		value := ""
		if raw, ok := record[mapping.SourceFieldName]; ok && raw != nil {
			switch typed := raw.(type) {
			case bool:
				value = strconv.FormatBool(typed)
			default:
				value = fmt.Sprint(typed)
			}
		}
		if strings.TrimSpace(value) == "" {
			value = mapping.DefaultValue
		}
		value, err := transform(value, mapping.Transformation)
		if err != nil {
			return nil, fmt.Errorf("mapping %q: %w", mapping.SourceFieldLabel, err)
		}
		if mapping.Required && strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("%s is required but has no value or default", mapping.SourceFieldLabel)
		}
		prepared = append(prepared, preparedMapping{
			selector: strings.TrimSpace(mapping.TargetSelector),
			target:   mapping.TargetType,
			value:    value,
		})
	}
	return prepared, nil
}

func fillMapping(ctx context.Context, mapping preparedMapping) error {
	const selectorRetries = 3
	const selectorRetryDelay = 500 * time.Millisecond

	if mapping.target == "file" {
		if strings.TrimSpace(mapping.value) == "" {
			return nil
		}
		path, err := filepath.Abs(strings.TrimSpace(mapping.value))
		if err != nil {
			return fmt.Errorf("resolve upload path: %w", err)
		}
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("access upload file %q: %w", path, err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("upload path %q is not a file", path)
		}
		_, err = chromedp.Run(ctx, chromedp.SetUploadFiles(mapping.selector, []string{path}))
		return err
	}

	script, err := fillScript(mapping)
	if err != nil {
		return err
	}
	for attempt := 0; attempt <= selectorRetries; attempt++ {
		message, err := runFillScript(ctx, script)
		if err != nil {
			return err
		}
		if message != "no element found" {
			if message != "" {
				return fmt.Errorf("%s", message)
			}
			return nil
		}
		if attempt == selectorRetries {
			return fmt.Errorf("%s", message)
		}
		timer := time.NewTimer(selectorRetryDelay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return nil
}

func runFillScript(ctx context.Context, script string) (string, error) {
	message, err := chromedp.Run(ctx, chromedp.Evaluate[string](script))
	if err != nil {
		return "", err
	}
	return message, nil
}

func transform(value, operation string) (string, error) {
	switch strings.TrimSpace(operation) {
	case "":
		return value, nil
	case "trim":
		return strings.TrimSpace(value), nil
	case "uppercase":
		return strings.ToUpper(value), nil
	case "lowercase":
		return strings.ToLower(value), nil
	default:
		return "", fmt.Errorf("unsupported transformation %q", operation)
	}
}

func fillScript(mapping preparedMapping) (string, error) {
	selector, err := json.Marshal(mapping.selector)
	if err != nil {
		return "", fmt.Errorf("encode selector: %w", err)
	}
	target, err := json.Marshal(mapping.target)
	if err != nil {
		return "", fmt.Errorf("encode target type: %w", err)
	}
	value, err := json.Marshal(mapping.value)
	if err != nil {
		return "", fmt.Errorf("encode field value: %w", err)
	}
	return fmt.Sprintf(`(() => {
  let element;
  try {
    element = document.querySelector(%s);
  } catch (error) {
    return "invalid CSS selector: " + error.message;
  }
  if (!element) return "no element found";
  const targetType = %s;
  const value = %s;
  if (targetType === "checkbox") {
    if (!(element instanceof HTMLInputElement) || element.type !== "checkbox") {
      return "target is not a checkbox";
    }
    element.checked = value.toLowerCase() === "true" || value === "1";
  } else {
    const expected = {
      input: HTMLInputElement,
      select: HTMLSelectElement,
      textarea: HTMLTextAreaElement,
    }[targetType];
    if (!expected || !(element instanceof expected)) return "target element type does not match";
    if (targetType === "input" && ["checkbox", "radio"].includes(element.type)) {
      return "use the checkbox target type for checkbox inputs";
    }
    const setter = Object.getOwnPropertyDescriptor(Object.getPrototypeOf(element), "value").set;
    setter.call(element, value);
    if (targetType === "select" && element.value !== value) return "value is not an available select option";
  }
  element.dispatchEvent(new Event("input", { bubbles: true }));
  element.dispatchEvent(new Event("change", { bubbles: true }));
  return "";
})()`, selector, target, value), nil
}
