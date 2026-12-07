package reclassify

import (
	"encoding/json"
	"fmt"

	"github.com/youerning/crawlog/internal/classify"
	"github.com/youerning/crawlog/internal/model"
	"github.com/youerning/crawlog/internal/store"
)

// Run re-applies the ruleset to stored events. It preserves an existing
// verified/first-party confidence because the exact IP is no longer available
// in truncate mode; a re-import is the way to re-verify from raw addresses.
func Run(st *store.Store, rules *classify.RuleSet, noise *classify.NoiseMatcher) (int, error) {
	rows, err := st.DB().Query(`SELECT id, ua, referer, referer_params, path, method, status, confidence
		FROM events`)
	if err != nil {
		return 0, err
	}
	type update struct {
		id                             int64
		kind, vendor, product, ruleID  string
		conf, refSource, refKind, refs string
		noise, asset, pageview         int
	}
	var updates []update
	for rows.Next() {
		var id int64
		var ua, ref, refParams, path, method, conf string
		var status int
		if err := rows.Scan(&id, &ua, &ref, &refParams, &path, &method, &status, &conf); err != nil {
			rows.Close()
			return 0, err
		}
		params := map[string]string{}
		if refParams != "" {
			_ = json.Unmarshal([]byte(refParams), &params)
		}
		info := classify.ParseReferer(ref)
		for k, v := range params {
			info.Params[k] = v
		}
		info.Source, info.Kind = classify.ResolveSource(info.Host, info.Params)
		cls := rules.Classify(ua, ref, path, info.Params)
		isNoise := noise.Match(ua, path)
		isAsset := classify.IsAssetPath(path)
		isPV := classify.IsPageview(method, status, isNoise, isAsset, path)
		newConf := conf
		if newConf != model.ConfidenceVerified && newConf != model.ConfidenceFirstParty {
			if cls.RuleID != "" {
				newConf = model.ConfidenceClaimed
			} else {
				newConf = ""
			}
		}
		updates = append(updates, update{
			id: id, kind: cls.Kind, vendor: cls.Vendor, product: cls.Product, ruleID: cls.RuleID,
			conf: newConf, refSource: info.Source, refKind: info.Kind,
			refs: refParams, noise: b2i(isNoise), asset: b2i(isAsset), pageview: b2i(isPV),
		})
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return 0, err
	}

	tx, err := st.DB().Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`UPDATE events SET client_kind=?, vendor=?, product=?, rule_id=?,
		confidence=?, referral_source=?, referral_kind=?, referer_params=?,
		is_noise=?, is_asset=?, is_pageview=?, rules_version=? WHERE id=?`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	for _, u := range updates {
		if _, err := stmt.Exec(u.kind, u.vendor, u.product, u.ruleID, u.conf, u.refSource, u.refKind,
			u.refs, u.noise, u.asset, u.pageview, rules.Version, u.id); err != nil {
			return 0, fmt.Errorf("update %d: %w", u.id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(updates), nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
