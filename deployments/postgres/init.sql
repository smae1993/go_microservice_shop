-- Demo credentials only. Each service has its own database and role.
CREATE ROLE identity_app LOGIN PASSWORD 'identity_demo';
CREATE ROLE catalog_app LOGIN PASSWORD 'catalog_demo';
CREATE ROLE order_app LOGIN PASSWORD 'order_demo';
CREATE ROLE inventory_app LOGIN PASSWORD 'inventory_demo';
CREATE ROLE payment_app LOGIN PASSWORD 'payment_demo';
CREATE DATABASE identity_db OWNER identity_app;
CREATE DATABASE catalog_db OWNER catalog_app;
CREATE DATABASE order_db OWNER order_app;
CREATE DATABASE inventory_db OWNER inventory_app;
CREATE DATABASE payment_db OWNER payment_app;
REVOKE CONNECT ON DATABASE identity_db FROM PUBLIC;
REVOKE CONNECT ON DATABASE catalog_db FROM PUBLIC;
REVOKE CONNECT ON DATABASE order_db FROM PUBLIC;
REVOKE CONNECT ON DATABASE inventory_db FROM PUBLIC;
REVOKE CONNECT ON DATABASE payment_db FROM PUBLIC;
