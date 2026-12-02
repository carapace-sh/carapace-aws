package customizations

import "slices"

var removals = map[string][]string{
	"ses": {
		"delete-verified-email-address",
		"list-verified-email-addresses",
		"verify-email-address",
	},
	"ec2": {
		"import-instance",
		"import-volume",
	},
	"emr": {
		"run-job-flow",
		"describe-job-flows",
		"add-job-flow-steps",
		"terminate-job-flows",
		"list-bootstrap-actions",
		"list-instance-groups",
		"set-termination-protection",
		"set-keep-job-flow-alive-when-no-steps",
		"set-visible-to-all-users",
		"set-unhealthy-node-replacement",
	},
	"kinesis": {
		"subscribe-to-shard",
	},
	"lexv2-runtime": {
		"start-conversation",
	},
	"lambda": {
		"invoke-with-response-stream",
	},
	"sagemaker-runtime": {
		"invoke-endpoint-with-response-stream",
	},
	"bedrock-runtime": {
		"invoke-model-with-bidirectional-stream",
		"invoke-model-with-response-stream",
		"converse-stream",
	},
	"bedrock-agent-runtime": {
		"invoke-agent",
		"invoke-flow",
		"invoke-inline-agent",
		"optimize-prompt",
		"retrieve-and-generate-stream",
		"agentic-retrieve-stream",
	},
	"bedrock-agentcore": {
		"invoke-code-interpreter",
	},
	"qbusiness": {
		"chat",
	},
	"iotsitewise": {
		"invoke-assistant",
	},
	"logs": {
		"get-log-object",
	},
	"polly": {
		"start-speech-synthesis-stream",
	},
	"connecthealth": {
		"start-medical-scribe-listening-session",
	},
	"devops-agent": {
		"send-message",
	},
	"sagemaker-gateway-runtime": {
		"invoke-global-inference-gateway-with-response-stream",
	},
	"sagemakertrainingsessionruntime": {
		"sample-training-session-with-response-stream",
	},
	"healthlake": {
		"update-profile-with-agent",
	},
}

func Removal(service, operation string) bool {
	if operations, ok := removals[service]; ok {
		return slices.Contains(operations, operation)
	}
	return false
}
