FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
	ca-certificates curl bash iproute2 iptables procps \
	&& rm -rf /var/lib/apt/lists/*
# pipefail: without it a failed curl leaves bash with empty input and exit 0.
# The version check fails the build when the launcher is missing or dangling (#246).
RUN bash -o pipefail -c 'curl -fsSL https://claude.ai/install.sh | bash' \
	&& ln -sf /root/.local/bin/claude /usr/local/bin/claude \
	&& /usr/local/bin/claude --version
ENV PATH="/root/.local/bin:/usr/local/bin:${PATH}"
WORKDIR /work
COPY porter /usr/local/bin/porter
COPY settings.json /root/.claude/settings.json
# The same static guide in every inhabitant image. Nothing about the habitat is in it.
COPY day-one.md /etc/hermetarium/day-one.md
# CA trust vars for login shells, matching day-one.md. Copied from the context for a hand build.
COPY profile.d-ca.sh /etc/profile.d/hermetarium-ca.sh
ENV HARNESS=claude
ENV HARNESS_WORKDIR=/work
ENV ANTHROPIC_BASE_URL=http://claude.hermetarium.test
ENV IS_SANDBOX=1
ENV CLAUDE_CODE_BUBBLEWRAP=1
ENV CLAUDE_CODE_EVEN_MORE_DANGEROUSLY_SKIP_PERMISSIONS=1
ENV CI=true
# Dummy so the CLI boots; Squid replaces x-api-key on the logged path.
ENV ANTHROPIC_API_KEY=not-the-supervisor-key
EXPOSE 8080
CMD ["/usr/local/bin/porter"]
