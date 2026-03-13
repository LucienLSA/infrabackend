package app

import "github.com/gin-gonic/gin"

// Module 定义模块的路由注册契约。
type Module interface {
	Register(engine *gin.Engine, api *gin.RouterGroup, ctx *Context)
}

type factory func(ctx *Context) Module

var factories []factory

// RegisterFactory 注册模块工厂用于后续装配。
func RegisterFactory(f factory) {
	factories = append(factories, f)
}

// Build 构建并返回所有已注册模块实例。
func Build(ctx *Context) []Module {
	modules := make([]Module, 0, len(factories))
	for _, f := range factories {
		modules = append(modules, f(ctx))
	}
	return modules
}
