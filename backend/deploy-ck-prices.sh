#!/usr/bin/env sh
# Deploys and Schedules the daily Card Kingdom price refresh.
set -eu
cd -- "$(dirname -- "$0")"
. ./config/deploy.env
. ./deploy-common.sh
DEPLOY_COMPONENT="Precios de Card Kingdom"
prepare_deploy "$@"
read_worker

cloud functions deploy "$CK_PRICES_NAME" --gen2 --trigger-http --no-allow-unauthenticated \
	--runtime="$RUNTIME" --region="$REGION" --source=. --entry-point=RefreshCKPrices --ignore-file=.gcloudignore --set-build-env-vars=GOFLAGS=-buildvcs=false \
	--service-account="$API_EMAIL" --build-service-account="projects/$PROJECT/serviceAccounts/$BUILD_EMAIL" \
	--memory=1Gi --timeout=540s --min-instances=0 --max-instances=1 --concurrency=1 \
	--set-env-vars="GOOGLE_CLOUD_PROJECT=$PROJECT,MUCHI_STORES_CONFIG=serverless_function_source_code/config/stores.yaml,MUCHI_TASK_REGION=$REGION,MUCHI_TASK_QUEUE=$TASK_QUEUE,MUCHI_TASK_URL=$WORKER_URL,MUCHI_TASK_SERVICE_ACCOUNT=$TASK_EMAIL" \
	--set-secrets="MUCHI_API_TOKEN=$MUCHI_API_TOKEN" --format=none
if "$DRY_RUN"; then
	CK_PRICES_URL="https://$CK_PRICES_NAME-PREVIEW.run.app"
	CK_PRICES_SERVICE=$CK_PRICES_NAME
else
	CK_PRICES_URL=$(cloud functions describe "$CK_PRICES_NAME" --gen2 --region="$REGION" --format='value(serviceConfig.uri)')
	CK_PRICES_SERVICE=$(cloud functions describe "$CK_PRICES_NAME" --gen2 --region="$REGION" --format='value(serviceConfig.service)')
fi
cloud run services add-iam-policy-binding "${CK_PRICES_SERVICE##*/}" --region="$REGION" \
	--member="serviceAccount:$TASK_EMAIL" --role=roles/run.invoker --condition=None --format=none
cloud services enable cloudscheduler.googleapis.com --format=none
existing_job=$(cloud scheduler jobs list --location="$REGION" --filter="name:$CK_PRICES_JOB" --format='value(name.basename())')
job_action=create
if [ "$existing_job" = "$CK_PRICES_JOB" ]; then job_action=update; fi
cloud scheduler jobs "$job_action" http "$CK_PRICES_JOB" --location="$REGION" \
	--schedule="$CK_PRICES_SCHEDULE" --time-zone="Etc/UTC" --uri="$CK_PRICES_URL" --http-method=POST \
	--oidc-service-account-email="$TASK_EMAIL" --oidc-token-audience="$CK_PRICES_URL" \
	--attempt-deadline=540s --format=none
printf '%s\n' '✅ Precios de Card Kingdom Desplegados y Programados'
