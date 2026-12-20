package sightingstorage

import (
	"context"
	"fmt"
)

func (s *Storage) seedData(ctx context.Context) error {
	sql := `
        INSERT INTO seal_species
            (name, latin_name, description, habitat)
        VALUES
            (
                'Байкальская нерпа',
                'Pusa sibirica',
                'Пресноводный вид тюленей',
                'Озеро Байкал'
            ),
            (
                'Каспийский тюлень',
                'Pusa caspica',
                'Эндемичный вид Каспийского моря',
                'Каспийское море'
            ),
            (
                'Кольчатая нерпа',
                'Pusa hispida',
                'Небольшой тюлень с кольцевидным рисунком на шерсти',
                'Арктические и субарктические воды'
            ),
            (
                'Гренландский тюлень',
                'Pagophilus groenlandicus',
                'Вид тюленей северных морей',
                'Северная Атлантика и Арктика'
            ),
            (
                'Обыкновенный тюлень',
                'Phoca vitulina',
                'Вид тюленей, обитающий в прибрежных водах',
                'Северная Атлантика и северная часть Тихого океана'
            ),
            (
                'Морской заяц',
                'Erignathus barbatus',
                'Крупный арктический тюлень с длинными вибриссами',
                'Арктические и субарктические моря'
            )
        ON CONFLICT (latin_name) DO NOTHING;

        INSERT INTO observation_regions
            (name, latitude, longitude)
        VALUES
            ('Озеро Байкал', 53.55, 108.15),
            ('Каспийское море', 42.00, 51.00),
            ('Белое море', 65.12, 35.65),
            ('Охотское море', 54.00, 150.00),
            ('Берингово море', 58.00, -175.00),
            ('Баренцево море', 74.00, 40.00)
        ON CONFLICT (name) DO NOTHING;
    `

	_, err := s.db.Exec(ctx, sql)
	if err != nil {
		return fmt.Errorf(
			"ошибка заполнения справочников: %w", err,
		)
	}

	return nil
}
