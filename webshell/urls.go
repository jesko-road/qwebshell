package webshell

import (
	"fmt"
	"net/url"
)

const (
	adminWebshellTmpl = "https://linkcloud-admin.qiniu.io/fullpage/ssh/%s"
	webshellWSTmpl    = "wss://jarvis-ws-inner-v2.niulinkcloud.com/wsv1/web2server?%s"
)

// AdminWebshellPage returns the admin webshell page URL for a node.
func AdminWebshellPage(nodeID string) string {
	return fmt.Sprintf(adminWebshellTmpl, nodeID)
}

// WebshellWSURL builds the websocket URL for command execution.
func WebshellWSURL(nodeID, userToken string) string {
	query := url.Values{
		"nodeID": {nodeID},
		"token":  {userToken},
	}
	return fmt.Sprintf(webshellWSTmpl, query.Encode())
}
