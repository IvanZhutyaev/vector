FROM python:3.13-slim
WORKDIR /app
ARG RAG_DEPS=0
COPY requirements.txt requirements-rag.txt ./
# Optional trusted CA bundle for build networks with a TLS proxy.
RUN --mount=type=secret,id=pip_ca \
    if [ -f /run/secrets/pip_ca ]; then export PIP_CERT=/run/secrets/pip_ca; fi && \
    if [ "$RAG_DEPS" = "1" ]; then set -- -r requirements-rag.txt; fi && \
    pip install --no-cache-dir -r requirements.txt "$@"
COPY app ./app
RUN chmod -R a+rX /app/app
EXPOSE 8000
CMD ["python", "-m", "app.main"]
