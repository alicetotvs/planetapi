CREATE TABLE planets (
    id UUID PRIMARY KEY,
    diameter BIGINT NOT NULL,
    distance_from_sun BIGINT NOT NULL,
    average_surface_temperature REAL,
    composition TEXT CHECK (composition IN ('rock', 'gas', 'ice'))
);