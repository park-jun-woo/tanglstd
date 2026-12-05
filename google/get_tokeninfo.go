//ff:func feature=google type=util control=sequence
//ff:what getTokeninfo — GET <base>/tokeninfo?id_token=… 를 보내 4xx·5xx 는 오류, 본문은 tokeninfo 로 읽는다
package google

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// getTokeninfo asks Google (base) to verify token's signature and expiry.
// token must already be JWT-shaped (isJWTShape), so it is put in the query
// as is. A transport error, a status >= 400 or an undecodable body is an
// error.
func getTokeninfo(ctx context.Context, base, token string) (tokeninfo, error) {
	var info tokeninfo
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/tokeninfo?id_token="+token, nil)
	if err != nil {
		return info, err
	}
	resp, err := currentClient().Do(req)
	if err != nil {
		return info, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return info, fmt.Errorf("google tokeninfo: status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return info, fmt.Errorf("google tokeninfo: decode: %w", err)
	}
	return info, nil
}
