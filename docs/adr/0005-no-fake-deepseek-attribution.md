# Do not fake DeepSeek app attribution

Users want to know which AI apps opened their pages, but most in-app browsers expose no stable app token, and DeepSeek's app has no confirmed marker in the wild. crawlog therefore attributes an app only when there is evidence (a UA token or an app-injected Referer parameter such as Doubao's XBridge marker) and sends unattributed WebViews to `Unknown WebView`. This makes the product look less capable than a heuristic that guesses, but a wrong attribution is worse than an honest unknown for GEO reporting.
