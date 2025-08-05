package llm

import (
	"context"
	"testing"
)

func TestAskOllama(t *testing.T) {
	ollamaService := NewOllamaService("http://localhost:11434/api/chat", "codegeex4")
	_, err := ollamaService.Ask(context.Background(), "Summarize the following text", "Artificial Intelligence (AI) has transformed software development, evolving from simple automation tools to sophisticated assistants that enhance coding, debugging, and optimization. Large Language Models (LLMs) like GPT and Gemini analyze code, detect vulnerabilities, and generate functional snippets, significantly improving efficiency. AI-driven tools such as GitHub Copilot and Tabnine provide real-time code suggestions, while AI-powered testing and deployment solutions automate bug detection and performance optimization, streamlining the entire development lifecycle. Despite these advancements, AI-generated code still requires human oversight to ensure quality, security, and adherence to best practices. Ethical concerns, such as bias in AI-generated code and potential job displacement, remain topics of debate. However, ongoing research aims to refine AI's contextual understanding, improve security, and integrate AI into DevOps pipelines, making software development more efficient and accessible. While AI may not replace human developers, it is poised to become an essential augmentation tool that enhances productivity and innovation.")
	if err != nil {
		t.Error(err)
	}
}
