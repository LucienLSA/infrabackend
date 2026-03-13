// Package celery 提供了与 Python Celery 任务队列集成的客户端封装
//
// 使用示例:
//
//	// 创建客户端
//	client, err := celery.NewClient(celery.CeleryClientConfig{
//		BrokerURL:            "redis://localhost:6379/0",
//		BackendURL:           "redis://localhost:6379/0",
//		Workers:              1,
//		TaskTimeout:          300,
//		ResultBackendEnabled: true,
//	})
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer client.Close()
//
//	// 调用 Python 任务
//	result, err := client.Delay("tasks.add", 3, 5)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	// 获取结果
//	value, err := result.Get()
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println("Result:", value)
package celery
