CREATE TABLE games (id integer PRIMARY KEY, team_id integer NOT NULL);
CREATE TABLE players (id integer PRIMARY KEY, game_id integer NOT NULL, captain_id integer NOT NULL, nickname text);
