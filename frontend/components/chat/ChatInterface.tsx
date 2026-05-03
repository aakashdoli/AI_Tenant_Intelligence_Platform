"use client";

import { useState, useEffect, useRef, FormEvent } from "react";
import { Send, Plus, Bot, User, ChevronDown, ExternalLink } from "lucide-react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import toast from "react-hot-toast";
import { getApiClient, extractErrorMessage } from "@/services/api";
import type { Chat, Message, ChatListResponse, Citation } from "@/types";
import { clsx } from "clsx";

export default function ChatInterface() {
  const [chats, setChats] = useState<Chat[]>([]);
  const [activeChatId, setActiveChatId] = useState<string | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [input, setInput] = useState("");
  const [loading, setLoading] = useState(false);
  const [sending, setSending] = useState(false);
  const bottomRef = useRef<HTMLDivElement>(null);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const fetchChats = async () => {
    try {
      const { data } = await getApiClient().get<ChatListResponse>("/chats");
      setChats(data.chats);
      if (!activeChatId && data.chats.length > 0) {
        setActiveChatId(data.chats[0].id);
      }
    } catch (err) {
      toast.error(extractErrorMessage(err));
    }
  };

  const fetchMessages = async (chatId: string) => {
    setLoading(true);
    try {
      const { data } = await getApiClient().get<{ messages: Message[]; count: number }>(`/chats/${chatId}/messages`);
      setMessages(data.messages);
    } catch (err) {
      toast.error(extractErrorMessage(err));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchChats(); }, []);
  useEffect(() => { if (activeChatId) fetchMessages(activeChatId); }, [activeChatId]);
  useEffect(() => { bottomRef.current?.scrollIntoView({ behavior: "smooth" }); }, [messages]);

  const createNewChat = async () => {
    try {
      const { data } = await getApiClient().post<Chat>("/chats", { title: "New Chat" });
      setChats((prev) => [data, ...prev]);
      setActiveChatId(data.id);
      setMessages([]);
    } catch (err) {
      toast.error(extractErrorMessage(err));
    }
  };

  const handleSend = async (e: FormEvent) => {
    e.preventDefault();
    if (!input.trim() || !activeChatId || sending) return;

    const userContent = input.trim();
    setInput("");

    // Optimistic user message
    const tempId = `temp-${Date.now()}`;
    setMessages((prev) => [
      ...prev,
      { id: tempId, chat_id: activeChatId, role: "user", content: userContent, tokens_used: 0, latency_ms: 0, model_used: "", created_at: new Date().toISOString() },
    ]);

    setSending(true);
    try {
      const { data } = await getApiClient().post<Message>(`/chats/${activeChatId}/messages`, { content: userContent });
      setMessages((prev) => [...prev.filter((m) => m.id !== tempId), data]);
    } catch (err) {
      setMessages((prev) => prev.filter((m) => m.id !== tempId));
      toast.error(extractErrorMessage(err));
    } finally {
      setSending(false);
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      handleSend(e as unknown as FormEvent);
    }
  };

  return (
    <div className="flex h-full">
      {/* Chat list sidebar */}
      <div className="w-64 flex-shrink-0 bg-white border-r border-gray-200 flex flex-col">
        <div className="px-4 py-4 border-b border-gray-100">
          <button
            onClick={createNewChat}
            className="flex items-center gap-2 w-full px-3 py-2 bg-brand-600 hover:bg-brand-700 text-white text-sm font-medium rounded-lg transition-colors"
          >
            <Plus className="w-4 h-4" />
            New Chat
          </button>
        </div>
        <div className="flex-1 overflow-y-auto scrollbar-thin px-2 py-2 space-y-1">
          {chats.map((chat) => (
            <button
              key={chat.id}
              onClick={() => setActiveChatId(chat.id)}
              className={clsx(
                "w-full text-left px-3 py-2.5 rounded-lg text-sm transition-colors truncate",
                activeChatId === chat.id
                  ? "bg-brand-50 text-brand-700 font-medium"
                  : "text-gray-600 hover:bg-gray-100"
              )}
            >
              {chat.title}
            </button>
          ))}
          {chats.length === 0 && (
            <p className="text-xs text-gray-400 text-center py-6">No chats yet</p>
          )}
        </div>
      </div>

      {/* Chat area */}
      <div className="flex-1 flex flex-col min-w-0">
        {/* Messages */}
        <div className="flex-1 overflow-y-auto scrollbar-thin px-6 py-6 space-y-6">
          {!activeChatId ? (
            <div className="flex flex-col items-center justify-center h-full text-center">
              <Bot className="w-12 h-12 text-gray-300 mb-4" />
              <p className="text-gray-500 text-sm">Start a new chat or select an existing one</p>
            </div>
          ) : loading ? (
            <div className="flex justify-center py-12">
              <div className="w-6 h-6 border-2 border-brand-500 border-t-transparent rounded-full animate-spin" />
            </div>
          ) : messages.length === 0 ? (
            <div className="flex flex-col items-center justify-center h-full text-center">
              <Bot className="w-12 h-12 text-gray-300 mb-4" />
              <p className="text-gray-500 text-sm">Ask anything about your documents</p>
            </div>
          ) : (
            messages.map((msg) => <MessageBubble key={msg.id} message={msg} />)
          )}
          {sending && (
            <div className="flex items-start gap-3">
              <div className="w-8 h-8 rounded-full bg-brand-100 flex items-center justify-center flex-shrink-0">
                <Bot className="w-4 h-4 text-brand-600" />
              </div>
              <div className="bg-white border border-gray-200 rounded-xl px-4 py-3">
                <div className="flex gap-1">
                  <span className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: "0ms" }} />
                  <span className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: "150ms" }} />
                  <span className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: "300ms" }} />
                </div>
              </div>
            </div>
          )}
          <div ref={bottomRef} />
        </div>

        {/* Input */}
        <div className="px-6 py-4 border-t border-gray-200 bg-white">
          <form onSubmit={handleSend} className="flex gap-3 items-end">
            <textarea
              ref={textareaRef}
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder="Ask a question about your documents… (Enter to send, Shift+Enter for newline)"
              rows={1}
              disabled={!activeChatId || sending}
              className="flex-1 resize-none px-4 py-3 border border-gray-300 rounded-xl text-sm focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent disabled:bg-gray-50 disabled:text-gray-400 min-h-[46px] max-h-40"
            />
            <button
              type="submit"
              disabled={!input.trim() || !activeChatId || sending}
              className="w-11 h-11 flex items-center justify-center bg-brand-600 hover:bg-brand-700 disabled:bg-gray-200 text-white rounded-xl transition-colors flex-shrink-0"
            >
              <Send className="w-4 h-4" />
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}

function MessageBubble({ message }: { message: Message }) {
  const [showCitations, setShowCitations] = useState(false);
  const isUser = message.role === "user";

  return (
    <div className={clsx("flex items-start gap-3", isUser && "flex-row-reverse")}>
      <div
        className={clsx(
          "w-8 h-8 rounded-full flex items-center justify-center flex-shrink-0",
          isUser ? "bg-slate-700" : "bg-brand-100"
        )}
      >
        {isUser ? (
          <User className="w-4 h-4 text-white" />
        ) : (
          <Bot className="w-4 h-4 text-brand-600" />
        )}
      </div>

      <div className={clsx("max-w-2xl", isUser && "items-end flex flex-col")}>
        <div
          className={clsx(
            "px-4 py-3 rounded-xl text-sm",
            isUser
              ? "bg-slate-800 text-white"
              : "bg-white border border-gray-200 text-gray-800"
          )}
        >
          {isUser ? (
            <p className="whitespace-pre-wrap">{message.content}</p>
          ) : (
            <div className="prose prose-sm max-w-none prose-p:leading-relaxed prose-pre:bg-slate-900 prose-pre:text-slate-100">
              <ReactMarkdown remarkPlugins={[remarkGfm]}>{message.content}</ReactMarkdown>
            </div>
          )}
        </div>

        {/* Citations */}
        {!isUser && message.citations && message.citations.length > 0 && (
          <div className="mt-2 w-full">
            <button
              onClick={() => setShowCitations(!showCitations)}
              className="flex items-center gap-1 text-xs text-gray-400 hover:text-gray-600 transition-colors"
            >
              <ExternalLink className="w-3 h-3" />
              {message.citations.length} source{message.citations.length !== 1 ? "s" : ""}
              <ChevronDown className={clsx("w-3 h-3 transition-transform", showCitations && "rotate-180")} />
            </button>
            {showCitations && (
              <div className="mt-2 space-y-2">
                {message.citations.map((c: Citation, i: number) => (
                  <div key={c.chunk_id} className="bg-gray-50 border border-gray-200 rounded-lg px-3 py-2.5 text-xs">
                    <div className="font-medium text-gray-700 mb-1">
                      [{i + 1}] {c.document_name} · Score: {c.score.toFixed(3)}
                    </div>
                    <p className="text-gray-500 line-clamp-3">{c.content}</p>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {/* Metadata */}
        {!isUser && message.latency_ms > 0 && (
          <p className="text-xs text-gray-300 mt-1">
            {message.latency_ms}ms · {message.tokens_used} tokens · {message.model_used}
          </p>
        )}
      </div>
    </div>
  );
}
