@echo off
rem Corre las suites QA de caja negra de MUCHI en Windows. La logica vive en qa.sh.
call "%~dp0run-bash.cmd" qa.sh %*
exit /b %errorlevel%
