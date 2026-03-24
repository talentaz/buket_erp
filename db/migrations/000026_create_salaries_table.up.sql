CREATE TABLE IF NOT EXISTS salaries (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    created_by_id INTEGER NOT NULL,
    user_group_id INTEGER NOT NULL,
    total_amount INTEGER,
    effective_date VARCHAR(255),
    work_day FLOAT,
    revenue INTEGER,
    defect INTEGER,
    prepay INTEGER,
    vacation FLOAT,
    vacation_active BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT salaries_user_id_fkey FOREIGN KEY (user_id)
        REFERENCES users (id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    
    CONSTRAINT salaries_created_by_id_fkey FOREIGN KEY (created_by_id)
        REFERENCES users (id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    
    CONSTRAINT salaries_user_group_id_fkey FOREIGN KEY (user_group_id)
        REFERENCES groups (id) ON UPDATE NO ACTION ON DELETE NO ACTION
);
