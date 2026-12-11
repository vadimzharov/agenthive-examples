# AgentHive examples

Small projects used to demonstrate [AgentHive](https://github.com/vadimzharov/agenthive)
features end to end.

| Example | What it shows |
|---|---|
| [`guestbook/`](guestbook/) | A Go web service with Redis. Issues in this repository are worked by an orchestrator agent that uses the **AgentHive access** capability to hand each issue to a worker agent, which develops, deploys and tests the change in its own **Kubernetes sandbox**. |
