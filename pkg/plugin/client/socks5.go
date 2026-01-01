// Copyright 2017 fatedier, fatedier@gmail.com
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build !frps

package client

import (
	"context"
	"io"
	"log"

	gosocks5 "github.com/things-go/go-socks5"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	netpkg "github.com/fatedier/frp/pkg/util/net"
)

func init() {
	Register(v1.PluginSocks5, NewSocks5Plugin)
}

type Socks5Plugin struct {
	server *gosocks5.Server
}

func NewSocks5Plugin(_ PluginContext, options v1.ClientPluginOptions) (Plugin, error) {
	opts := options.(*v1.Socks5PluginOptions)

	// Keep logging behavior equivalent to the original implementation:
	// log.New(io.Discard, "", log.LstdFlags)
	logger := gosocks5.NewLogger(
		log.New(io.Discard, "", log.LstdFlags),
	)

	serverOpts := []gosocks5.Option{
		gosocks5.WithLogger(logger),
	}

	if opts.Username != "" || opts.Password != "" {
		serverOpts = append(
			serverOpts,
			gosocks5.WithCredential(
				gosocks5.StaticCredentials{
					opts.Username: opts.Password,
				},
			),
		)
	}

	return &Socks5Plugin{
		server: gosocks5.NewServer(serverOpts...),
	}, nil
}

func (sp *Socks5Plugin) Handle(_ context.Context, connInfo *ConnectionInfo) {
	defer connInfo.Conn.Close()

	wrapConn := netpkg.WrapReadWriteCloserToConn(
		connInfo.Conn,
		connInfo.UnderlyingConn,
	)

	// Supports CONNECT and UDP ASSOCIATE
	_ = sp.server.ServeConn(wrapConn)
}

func (sp *Socks5Plugin) Name() string {
	return v1.PluginSocks5
}

func (sp *Socks5Plugin) Close() error {
	return nil
}
