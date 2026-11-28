
                        --MARBLE database tables

--on terminal search for sql shell
    -- In the psql shell, backslash commands must not have a semicolon.
-- run \l(backward slash) on shell terminal to display all databases()
--run CREATE DATABASE marble;
-- run \l to verify the database was created successfully
--run {\c marble} to connect to specified marble database we created

-- to run this script, we use
    --marble=# source /path/to/create-tables.sql
        --From the above structure, execution command wil be
            --marble=# \i 'C:/Users/Administrator/Desktop/QuikMode/marble_engine/database/tables.sql'

--And ourscript has been executed successfull

--\dt   all tables in that database

                    --Table creation 
-- Drop in reverse dependency order
DROP TABLE IF EXISTS payment, order_product, orders, products, mpesa, bank,
                     business, business_owner, customers CASCADE;
                     
                     --Table description
        --\d (table name)

CREATE TABLE customers (
    cust_id     SERIAL PRIMARY KEY,
    c_name      varchar(255) NOT NULL,
    c_mname     varchar(255),
    c_sname     varchar(255),
    email       varchar(255),
    contact     varchar(15),
    created_at  timestamptz DEFAULT now()
);

CREATE TABLE business_owner (
    id          SERIAL PRIMARY KEY,
    fname       varchar(255) NOT NULL,
    mname       varchar(255),
    surname     varchar(255),
    contact1    varchar(15) NOT NULL,
    contact2    varchar(15),
    email       varchar(255),
    p_image     varchar(255),
    national_id bigint NOT NULL,
    created_at  timestamptz DEFAULT now()
);

CREATE TABLE business (
    b_id               SERIAL PRIMARY KEY,
    id                 int,
    b_name             varchar(255) NOT NULL,
    operation_location varchar(255),
    b_image            varchar(255),
    service_cont       varchar(15) NOT NULL,
    business_cont      varchar(15) NOT NULL,
    created_at         timestamptz DEFAULT now(),
    CONSTRAINT business_to_businessowner
        FOREIGN KEY (id) REFERENCES business_owner(id)
);

CREATE TABLE products (
    p_id        SERIAL PRIMARY KEY,
    b_id        int,
    p_name      varchar(255) NOT NULL,
    price       numeric(12,2) NOT NULL,
    p_image     varchar(255) NOT NULL,
    created_at  timestamptz DEFAULT now(),
    CONSTRAINT products_to_business
        FOREIGN KEY (b_id) REFERENCES business(b_id)
);

CREATE TABLE mpesa (
    id       SERIAL PRIMARY KEY,
    b_id     int,
    contact  varchar(15) NOT NULL,
    CONSTRAINT mpesa_to_business
        FOREIGN KEY (b_id) REFERENCES business(b_id)
);

CREATE TABLE bank (
    id          SERIAL PRIMARY KEY,
    b_id        int,
    account_no  bigint NOT NULL,
    CONSTRAINT bank_to_business
        FOREIGN KEY (b_id) REFERENCES business(b_id)
);

CREATE TABLE orders (
    order_id      SERIAL PRIMARY KEY,
    b_id          int,
    total_amount  numeric(12,2) NOT NULL,
    order_status  varchar(255),
    delivery_loc  varchar(255),
    customer_id   int NOT NULL,
    created_at    timestamptz DEFAULT now(),
    CONSTRAINT orders_to_business
        FOREIGN KEY (b_id) REFERENCES business(b_id),
    CONSTRAINT customer_to_orders
        FOREIGN KEY (customer_id) REFERENCES customers(cust_id)
);

CREATE TABLE order_product (
    id        SERIAL PRIMARY KEY,
    order_id  int,
    p_name    varchar(255),
    price     numeric(12,2) NOT NULL,
    quantity  int NOT NULL,
    CONSTRAINT orderproduct_to_orders
        FOREIGN KEY (order_id) REFERENCES orders(order_id)
);

CREATE TABLE payment (
    tranc_id    SERIAL PRIMARY KEY,
    order_id    int,
    cust_id     int,
    amount      numeric(12,2) NOT NULL,
    created_at  timestamptz DEFAULT now(),
    CONSTRAINT payment_to_orders
        FOREIGN KEY (order_id) REFERENCES orders(order_id),
    CONSTRAINT customer_to_payment
        FOREIGN KEY (cust_id) REFERENCES customers(cust_id)
);