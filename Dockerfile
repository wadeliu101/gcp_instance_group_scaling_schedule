FROM golang:1.17-bullseye

ENV DEBIAN_FRONTEND noninteractive

COPY --from=hashicorp/terraform:light /bin/terraform /usr/local/bin/terraform
COPY --from=google/cloud-sdk:355.0.0-debian_component_based /google-cloud-sdk /google-cloud-sdk

RUN apt-get update && \
    apt-get install -y bash-completion python3 curl git vim && \
    ln -s /google-cloud-sdk/bin/gcloud /usr/local/bin/gcloud && \
    ln -s /google-cloud-sdk/bin/gsutil /usr/local/bin/gsutil && \
    ln -s /google-cloud-sdk/bin/bq /usr/local/bin/bq && \
    cp /google-cloud-sdk/completion.bash.inc /usr/share/bash-completion/completions/google-cloud-sdk && \
    terraform -install-autocomplete && \
    echo "source /usr/share/bash-completion/completions/google-cloud-sdk\nsource /usr/share/bash-completion/bash_completion" >> /root/.bashrc
    

VOLUME [ "/root" ]