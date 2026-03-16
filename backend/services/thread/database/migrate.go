package database

import (
	"log"

	"github.com/HappyNaCl/tpa-web/backend/services/thread/model"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`)

	db.Exec(`CREATE OR REPLACE FUNCTION damerau_levenshtein(s1 TEXT, s2 TEXT)
	RETURNS INTEGER AS $$
	DECLARE
		len_s1 INT := LENGTH(s1);
		len_s2 INT := LENGTH(s2);
		dist INTEGER[][];
		i INT;
		j INT;
		cost INT;
		s1_char TEXT;
		s2_char TEXT;
	BEGIN
		dist := ARRAY[]::INTEGER[][];
	
		FOR i IN 0..len_s1 LOOP
			dist := dist || ARRAY[(SELECT ARRAY_FILL(0, ARRAY[len_s2 + 1]))];
		END LOOP;
	
		FOR i IN 0..len_s1 LOOP
			dist[i+1][1] := i;
		END LOOP;
	
		FOR j IN 0..len_s2 LOOP
			dist[1][j+1] := j;
		END LOOP;
	
		FOR i IN 1..len_s1 LOOP
			s1_char := SUBSTRING(s1, i, 1);
			FOR j IN 1..len_s2 LOOP
				s2_char := SUBSTRING(s2, j, 1);
	
				IF s1_char = s2_char THEN
					cost := 0;
				ELSE
					cost := 1;
				END IF;
	
				dist[i+1][j+1] := LEAST(
					dist[i][j+1] + 1,
					dist[i+1][j] + 1,
					dist[i][j] + cost
				);
	
				IF i > 1 AND j > 1 AND
				   s1_char = SUBSTRING(s2, j - 1, 1) AND
				   SUBSTRING(s1, i - 1, 1) = s2_char THEN
					dist[i+1][j+1] := LEAST(
						dist[i+1][j+1],
						dist[i-1][j-1] + cost
					);
				END IF;
			END LOOP;
		END LOOP;
	
		RETURN dist[len_s1+1][len_s2+1];
	END;
	$$ LANGUAGE plpgsql;`)
	

	db.Migrator().DropTable("thread_categories_threads")
	db.Migrator().DropTable("thread_tags_threads")
	db.Migrator().DropTable(&model.ThreadCategory{})
	db.Migrator().DropTable(&model.Thread{})
	db.Migrator().DropTable(&model.ThreadMedia{})
	db.Migrator().DropTable(&model.Tag{})


	db.AutoMigrate(&model.ThreadCategory{})
	db.AutoMigrate(&model.Thread{})
	db.AutoMigrate(&model.ThreadMedia{})
	db.AutoMigrate(&model.Tag{})

	err := db.AutoMigrate()
	if err != nil {
		return err
	}

	log.Println("[INFO] Migrations completed successfully")
	return nil
}