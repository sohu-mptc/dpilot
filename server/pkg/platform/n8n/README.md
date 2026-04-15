n8n目录下的代码是访问n8n的sdk，你要帮我生成这个sdk。要求如下:
1. n8n工作流完整地址是: https://n8ndev.mptc.sohu-inc.com/webhook/770de220-aa38-4a76-a45a-1198f3ccf688, 当用户在调用 n8n 工作流时，只需要传入url参数 "/webhook/770de220-aa38-4a76-a45a-1198f3ccf688"
2. 用户除传入正确的url外, 还需要在 body 中发送一个 json 结构, 类似: '{"a":5,"b":3}'
3. 工作流始终以json结构返回结果

按照上述需求，使用golang生成访问n8n的 sdk 代码