package classify

import (
	"encoding/json"
	"net/url"
	"sort"
	"strings"
)

// RefererInfo is a privacy-preserving view of the Referer header.
type RefererInfo struct {
	Normalized string
	Host       string
	Params     map[string]string
	ParamsJSON string
	Source     string
	Kind       string // ai, search, social, other
}

var allowedParams = map[string]bool{
	"utm_source": true, "utm_medium": true, "utm_campaign": true,
	"utm_content": true, "utm_term": true, "utm_id": true,
	"xbridge": true, "use_xbridge3": true, "use_xbridge": true,
	"loader_name": true, "need_sec_link": true, "sec_link_scene": true,
	"theme": true, "gclid": true, "fbclid": true, "msclkid": true,
	"ref": true, "source": true,
}

type sourceRule struct {
	name string
	kind string
}

var hostSources = map[string]sourceRule{
	"chatgpt.com":           {"ChatGPT", "ai"},
	"chat.openai.com":       {"ChatGPT", "ai"},
	"openai.com":            {"ChatGPT", "ai"},
	"perplexity.ai":         {"Perplexity", "ai"},
	"claude.ai":             {"Claude", "ai"},
	"gemini.google.com":     {"Gemini", "ai"},
	"bard.google.com":       {"Gemini", "ai"},
	"copilot.microsoft.com": {"Copilot", "ai"},
	"deepseek.com":          {"DeepSeek", "ai"},
	"chat.deepseek.com":     {"DeepSeek", "ai"},
	"doubao.com":            {"Doubao", "ai"},
	"yuanbao.tencent.com":   {"Yuanbao", "ai"},
	"kimi.com":              {"Kimi", "ai"},
	"kimi.moonshot.cn":      {"Kimi", "ai"},
	"tongyi.aliyun.com":     {"Qwen", "ai"},
	"qwen.ai":               {"Qwen", "ai"},
	"yiyan.baidu.com":       {"Wenxin", "ai"},
	"chatglm.cn":            {"ChatGLM", "ai"},
	"zhipuai.cn":            {"ChatGLM", "ai"},
	"hunyuan.tencent.com":   {"Hunyuan", "ai"},
	"metaso.cn":             {"Metaso", "ai"},
	"n.cn":                  {"n.cn", "ai"},
	"google.com":            {"Google", "search"},
	"www.google.com":        {"Google", "search"},
	"bing.com":              {"Bing", "search"},
	"www.bing.com":          {"Bing", "search"},
	"baidu.com":             {"Baidu", "search"},
	"www.baidu.com":         {"Baidu", "search"},
	"sogou.com":             {"Sogou", "search"},
	"yandex.com":            {"Yandex", "search"},
	"duckduckgo.com":        {"DuckDuckGo", "search"},
	"weibo.com":             {"Weibo", "social"},
	"x.com":                 {"X", "social"},
	"twitter.com":           {"X", "social"},
	"facebook.com":          {"Facebook", "social"},
	"linkedin.com":          {"LinkedIn", "social"},
	"zhihu.com":             {"Zhihu", "social"},
}

// utmSource sources. Apps often send utm_source instead of a real referer.
var utmSources = map[string]sourceRule{
	"chatgpt.com":   {"ChatGPT", "ai"},
	"chatgpt":       {"ChatGPT", "ai"},
	"openai":        {"ChatGPT", "ai"},
	"perplexity":    {"Perplexity", "ai"},
	"perplexity.ai": {"Perplexity", "ai"},
	"claude":        {"Claude", "ai"},
	"claude.ai":     {"Claude", "ai"},
	"gemini":        {"Gemini", "ai"},
	"copilot":       {"Copilot", "ai"},
	"deepseek":      {"DeepSeek", "ai"},
	"doubao":        {"Doubao", "ai"},
	"yuanbao":       {"Yuanbao", "ai"},
	"kimi":          {"Kimi", "ai"},
	"qwen":          {"Qwen", "ai"},
	"tongyi":        {"Qwen", "ai"},
	"wenxin":        {"Wenxin", "ai"},
	"google":        {"Google", "search"},
	"bing":          {"Bing", "search"},
	"baidu":         {"Baidu", "search"},
}

// ParseReferer normalizes a Referer header, keeps only allowlisted query
// parameters, and identifies the referral source.
func ParseReferer(raw string) RefererInfo {
	info := RefererInfo{Params: map[string]string{}}
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "-" {
		info.ParamsJSON = "{}"
		return info
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		if len(raw) > 512 {
			raw = raw[:512]
		}
		info.Normalized = raw
		info.ParamsJSON = "{}"
		return info
	}
	host := strings.ToLower(u.Hostname())
	info.Host = host
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme == "" {
		scheme = "https"
	}
	info.Normalized = scheme + "://" + host + path

	for key, values := range u.Query() {
		lk := strings.ToLower(key)
		if !allowedParams[lk] && !strings.HasPrefix(lk, "xbridge") {
			continue
		}
		if len(values) > 0 {
			info.Params[lk] = values[0]
		}
	}
	if data, err := json.Marshal(info.Params); err == nil {
		info.ParamsJSON = string(data)
	} else {
		info.ParamsJSON = "{}"
	}

	// UTM source wins: apps often rewrite the landing URL and leave a self
	// referer, so the real source only survives in utm_source.
	info.Source, info.Kind = ResolveSource(host, info.Params)
	return info
}

// ResolveSource maps a Referer host and allowlisted parameters to a product
// and source kind (ai/search/social).
func ResolveSource(host string, params map[string]string) (string, string) {
	if v, ok := params["utm_source"]; ok {
		if sr, ok := utmSources[strings.ToLower(strings.TrimSpace(v))]; ok {
			return sr.name, sr.kind
		}
	}
	if sr, ok := lookupHost(host); ok {
		return sr.name, sr.kind
	}
	// ByteDance's in-app browser rewrites URLs with XBridge parameters. This
	// survives even when the app UA is stripped.
	if _, ok := params["use_xbridge3"]; ok {
		return "Doubao", "ai"
	}
	return "", ""
}

func lookupHost(host string) (sourceRule, bool) {
	if sr, ok := hostSources[host]; ok {
		return sr, true
	}
	labels := strings.Split(host, ".")
	for i := 1; i < len(labels)-1; i++ {
		if sr, ok := hostSources[strings.Join(labels[i:], ".")]; ok {
			return sr, true
		}
	}
	return sourceRule{}, false
}

// ParamKeys returns sorted allowlisted parameter keys, for debugging/tests.
func ParamKeys(info RefererInfo) []string {
	keys := make([]string, 0, len(info.Params))
	for k := range info.Params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
