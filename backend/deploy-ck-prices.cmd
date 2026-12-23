@echo off
rem Despliega el refresco diario de precios de Card Kingdom de MUCHI en Windows. La logica vive en deploy-ck-prices.sh.
call "%~dp0..\run-bash.cmd" backend/deploy-ck-prices.sh %*
exit /b %errorlevel%
