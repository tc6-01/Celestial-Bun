package http

import "github.com/gotomicro/ego/server/egin"

func ServerHttp() *egin.Component {
	e := egin.Load("server.http").Build()
	emptyGroup := e.Group("/")
	// here put some interceptor to own a public function
	emptyGroup.Use()
	emptyGroup.GET("caclute")
	return e
}
