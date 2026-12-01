CREATE TABLE sized (
    id          INTEGER NOT NULL,
    a_char      CHAR(255),
    b_char      CHAR(16) NOT NULL,
    c_char      CHAR,
    d_varchar   VARCHAR(36) NOT NULL,
    e_bool      BOOLEAN(2) NOT NULL,
    f_num       NUMERIC(10,2) NOT NULL,
    g_num       NUMERIC(10, 2),
    h_float     FLOAT(8) NOT NULL,
    i_int       INT(11) NOT NULL,
    j_int       INT(11),
    k_dt        DATETIME(3),
    l_blob      BLOB(16)
);
