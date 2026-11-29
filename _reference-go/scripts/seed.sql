pragma foreign_keys = ON;

begin;

insert into users(id, name, email, hashed_password, created)
values
    (
        1,
        'Camille Tremblay',
        'camille@example.com',
        '$2a$12$ItGTU9HWHKoCioIL94rIdeXHqYxFKPYK00FbG6cBwyja6FTI/epL6',
        '2026-05-04 14:20:00'
    ),
    (
        2,
        'Alex Nguyen',
        'alex@example.com',
        '$2a$12$ItGTU9HWHKoCioIL94rIdeXHqYxFKPYK00FbG6cBwyja6FTI/epL6',
        '2026-05-11 09:45:00'
    ),
    (
        3,
        'Sofia Benali',
        'sofia@example.com',
        '$2a$12$ItGTU9HWHKoCioIL94rIdeXHqYxFKPYK00FbG6cBwyja6FTI/epL6',
        '2026-05-18 18:05:00'
    ),
    (
        4,
        'Thomas Roy',
        'thomas@example.com',
        '$2a$12$ItGTU9HWHKoCioIL94rIdeXHqYxFKPYK00FbG6cBwyja6FTI/epL6',
        '2026-06-02 12:30:00'
    );

insert into shops(
    id,
    owner_user_id,
    name,
    description,
    street_address,
    city_id,
    created
)
values
    (
        1,
        4,
        'Les Givrés',
        'Artisan glacier montréalais proposant des crèmes glacées, des sorbets et des options véganes dans plusieurs quartiers.',
        '2730, rue Masson',
        171,
        '2026-04-01 10:00:00'
    ),
    (
        2,
        1,
        'Crèmerie Meu Meu',
        'Crèmerie de la rue Saint-Denis connue pour ses parfums de crème glacée et ses sorbets.',
        '4458, rue Saint-Denis',
        171,
        '2026-04-02 10:00:00'
    ),
    (
        3,
        2,
        'Hoche Glacé',
        'Bar laitier d''Hochelaga offrant de la crème glacée molle classique ou végane, des sorbets, des boissons rafraîchissantes et du café.',
        '2225, avenue Bennett',
        171,
        '2026-04-03 10:00:00'
    ),
    (
        4,
        3,
        'Le Blueboy',
        'Bar laitier du Plateau-Mont-Royal servant des créations glacées colorées, de la crème glacée molle et des garnitures variées.',
        '150, avenue du Mont-Royal Est',
        171,
        '2026-04-04 10:00:00'
    ),
    (
        5,
        4,
        'Earnest Ice Cream',
        'Glacier artisanal de Vancouver proposant des crèmes glacées en boules ou en pots ainsi que plusieurs parfums végétaliens sans produits laitiers.',
        '3992 Fraser Street',
        321,
        '2026-04-05 10:00:00'
    ),
    (
        6,
        1,
        'Village Ice Cream',
        'Boutique originale de Village Ice Cream, où les crèmes glacées sont préparées sur place chaque jour avec plusieurs parfums végétaliens.',
        '431 10 Avenue SE',
        38,
        '2026-04-06 10:00:00'
    ),
    (
        7,
        2,
        'Kind Ice Cream',
        'Glacier indépendant d''Edmonton préparant des crèmes glacées en petits lots, dont des sorbets et une gamme sans produits laitiers.',
        '9551 76 Avenue NW',
        86,
        '2026-04-07 10:00:00'
    ),
    (
        8,
        3,
        'Dandy''s Artisan Ice Cream',
        'Glacier artisanal de Regina préparant ses crèmes glacées en petits lots avec des garnitures maison et des options végétaliennes.',
        '4570 Albert Street',
        230,
        '2026-04-08 10:00:00'
    ),
    (
        9,
        4,
        'Chaeban Ice Cream',
        'Glacier familial de Winnipeg fabriquant ses crèmes glacées localement, avec une gamme végétalienne sans produits laitiers.',
        '390 Osborne Street',
        348,
        '2026-04-09 10:00:00'
    ),
    (
        10,
        1,
        'ruru baked',
        'Crèmerie torontoise produisant en petits lots des crèmes glacées de type custard et quelques parfums végétaliens.',
        '659 Lansdowne Avenue',
        315,
        '2026-04-10 10:00:00'
    ),
    (
        11,
        2,
        'Moo Shu Ice Cream & Kitchen',
        'Crèmerie d''Ottawa reconnue pour ses parfums originaux et changeants, ses cornets gaufrés maison et ses options végétaliennes.',
        '1130 Wellington Street West, local 1',
        198,
        '2026-04-11 10:00:00'
    ),
    (
        12,
        3,
        'Tutto Gelato',
        'Gelateria de tradition italienne établie à Québec, proposant du gelato artisanal, des sorbets aux fruits et des granités.',
        '716, rue Saint-Jean',
        354,
        '2026-04-12 10:00:00'
    ),
    (
        13,
        4,
        'Lost & Found Ice Cream',
        'Crèmerie de Moncton fabriquant ses glaces en petits lots et servant aussi de la crème glacée molle maison, avec plusieurs options alimentaires.',
        '108 St. George Street',
        169,
        '2026-04-13 10:00:00'
    ),
    (
        14,
        1,
        'Dee Dee''s Ice Cream',
        'Crèmerie locale établie à Halifax depuis 2010, proposant des crèmes glacées maison et des sorbets.',
        '5668 Nora Bernard Street',
        352,
        '2026-04-14 10:00:00'
    ),
    (
        15,
        2,
        'Truckin'' Roll',
        'Commerce saisonnier de Charlottetown spécialisé dans la crème glacée roulée préparée sur commande, avec des options végétaliennes.',
        '20 Church Street',
        51,
        '2026-04-15 10:00:00'
    ),
    (
        16,
        3,
        'Sweet Rock Ice Cream',
        'Crèmerie de St. John''s préparant des glaces artisanales inspirées de Terre-Neuve avec des ingrédients locaux lorsque possible.',
        '174 Water Street',
        353,
        '2026-04-16 10:00:00'
    );

insert into shop_categories(shop_id, category_id)
values
    (1, 1),
    (1, 3),
    (1, 5),
    (1, 10),
    (2, 1),
    (2, 5),
    (3, 3),
    (3, 5),
    (3, 10),
    (3, 11),
    (4, 1),
    (4, 3),
    (5, 1),
    (5, 10),
    (5, 11),
    (6, 1),
    (6, 10),
    (7, 1),
    (7, 5),
    (7, 10),
    (7, 11),
    (7, 12),
    (8, 1),
    (8, 10),
    (8, 11),
    (9, 1),
    (9, 10),
    (9, 11),
    (10, 1),
    (10, 10),
    (11, 1),
    (11, 10),
    (12, 2),
    (12, 5),
    (12, 9),
    (13, 1),
    (13, 3),
    (13, 10),
    (13, 11),
    (13, 12),
    (14, 1),
    (14, 5),
    (14, 12),
    (15, 1),
    (15, 6),
    (15, 10),
    (16, 1);

insert into shop_images(id, shop_id, url, caption)
values
    (
        1,
        1,
        'https://images.unsplash.com/photo-1563805042-7684c019e1cb?auto=format&fit=crop&w=1200&q=80',
        'Coupe glacée au chocolat et aux biscuits — photo d''illustration.'
    ),
    (
        2,
        2,
        'https://images.unsplash.com/photo-1501443762994-82bd5dace89a?auto=format&fit=crop&w=1200&q=80',
        'Assortiment de cornets colorés — photo d''illustration.'
    ),
    (
        3,
        3,
        'https://images.unsplash.com/photo-1497034825429-c343d7c6a68f?auto=format&fit=crop&w=1200&q=80',
        'Cornet de crème glacée rose et blanche — photo d''illustration.'
    ),
    (
        4,
        4,
        'https://images.unsplash.com/photo-1488900128323-21503983a07e?auto=format&fit=crop&w=1200&q=80',
        'Bâtonnets glacés aux petits fruits — photo d''illustration.'
    ),
    (
        5,
        5,
        'https://images.unsplash.com/photo-1567206563064-6f60f40a2b57?auto=format&fit=crop&w=1200&q=80',
        'Comptoir de gelato aux parfums variés — photo d''illustration.'
    ),
    (
        6,
        6,
        'https://images.unsplash.com/photo-1570197788417-0e82375c9371?auto=format&fit=crop&w=1200&q=80',
        'Boules de crème glacée servies dans une coupe — photo d''illustration.'
    ),
    (
        7,
        7,
        'https://images.unsplash.com/photo-1576506295286-5cda18df43e7?auto=format&fit=crop&w=1200&q=80',
        'Cornet gaufré dégusté devant une crèmerie — photo d''illustration.'
    ),
    (
        8,
        8,
        'https://images.unsplash.com/photo-1579954115545-a95591f28bfc?auto=format&fit=crop&w=1200&q=80',
        'Cornet de crème glacée servi à l''extérieur — photo d''illustration.'
    ),
    (
        9,
        9,
        'https://images.unsplash.com/photo-1560008581-09826d1de69e?auto=format&fit=crop&w=1200&q=80',
        'Crème glacée artisanale aux garnitures colorées — photo d''illustration.'
    ),
    (
        10,
        10,
        'https://images.unsplash.com/photo-1563589173312-476d8c36b242?auto=format&fit=crop&w=1200&q=80',
        'Sélection de parfums glacés — photo d''illustration.'
    ),
    (
        11,
        11,
        'https://images.unsplash.com/photo-1560801619-01d71da0f70c?auto=format&fit=crop&w=1200&q=80',
        'Dessert glacé prêt à déguster — photo d''illustration.'
    ),
    (
        12,
        12,
        'https://images.unsplash.com/photo-1598268121084-c8f7126e0cef?auto=format&fit=crop&w=1200&q=80',
        'Boules de crème glacée aux parfums variés — photo d''illustration.'
    ),
    (
        13,
        13,
        'https://images.unsplash.com/photo-1559703248-dcaaec9fab78?auto=format&fit=crop&w=1200&q=80',
        'Crème glacée garnie pour une pause gourmande — photo d''illustration.'
    ),
    (
        14,
        14,
        'https://images.unsplash.com/photo-1516559828984-fb3b99548b21?auto=format&fit=crop&w=1200&q=80',
        'Cornet généreux aux couleurs estivales — photo d''illustration.'
    ),
    (
        15,
        15,
        'https://images.unsplash.com/photo-1629385697093-57be2cc97fa6?auto=format&fit=crop&w=1200&q=80',
        'Dessert glacé présenté sur un comptoir — photo d''illustration.'
    ),
    (
        16,
        16,
        'https://images.unsplash.com/photo-1627222295124-f8b3fc09e47f?auto=format&fit=crop&w=1200&q=80',
        'Cornet de crème glacée prêt à servir — photo d''illustration.'
    ),
    (
        17,
        9,
        'https://images.unsplash.com/photo-1633933358116-a27b902fad35?auto=format&fit=crop&w=1200&q=80',
        'Autre création glacée de la maison — photo d''illustration.'
    ),
    (
        18,
        10,
        'https://images.unsplash.com/photo-1554118811-1e0d58224f24?auto=format&fit=crop&w=1200&q=80',
        'Ambiance chaleureuse à l''intérieur — photo d''illustration.'
    ),
    (
        19,
        11,
        'https://images.unsplash.com/photo-1495474472287-4d71bcdd2085?auto=format&fit=crop&w=1200&q=80',
        'Boisson chaude pour accompagner un dessert — photo d''illustration.'
    ),
    (
        20,
        12,
        'https://images.unsplash.com/photo-1445116572660-236099ec97a0?auto=format&fit=crop&w=1200&q=80',
        'Salle accueillante de la crèmerie — photo d''illustration.'
    ),
    (
        21,
        13,
        'https://images.unsplash.com/photo-1559925393-8be0ec4767c8?auto=format&fit=crop&w=1200&q=80',
        'Comptoir prêt à recevoir les visiteurs — photo d''illustration.'
    ),
    (
        22,
        14,
        'https://images.unsplash.com/photo-1551024506-0bccd828d307?auto=format&fit=crop&w=1200&q=80',
        'Desserts colorés offerts sur place — photo d''illustration.'
    ),
    (
        23,
        15,
        'https://images.unsplash.com/photo-1550617931-e17a7b70dce2?auto=format&fit=crop&w=1200&q=80',
        'Petites douceurs pour accompagner une glace — photo d''illustration.'
    ),
    (
        24,
        16,
        'https://images.unsplash.com/photo-1565958011703-44f9829ba187?auto=format&fit=crop&w=1200&q=80',
        'Dessert soigneusement dressé — photo d''illustration.'
    ),
    (
        25,
        14,
        'https://images.unsplash.com/photo-1578985545062-69928b1d9587?auto=format&fit=crop&w=1200&q=80',
        'Gâteau gourmand à partager — photo d''illustration.'
    ),
    (
        26,
        15,
        'https://images.unsplash.com/photo-1486427944299-d1955d23e34d?auto=format&fit=crop&w=1200&q=80',
        'Assortiment de desserts fraîchement préparés — photo d''illustration.'
    ),
    (
        27,
        16,
        'https://images.unsplash.com/photo-1464349095431-e9a21285b5f3?auto=format&fit=crop&w=1200&q=80',
        'Dessert festif aux couleurs de la maison — photo d''illustration.'
    );

insert into reviews(id, shop_id, user_id, rating, text, created)
values
    (
        1,
        1,
        1,
        5,
        'Beaucoup de choix et un sorbet vraiment rafraîchissant. J''ai aussi apprécié les options véganes.',
        '2026-06-14 19:10:00'
    ),
    (
        2,
        1,
        2,
        4,
        'Les parfums changent et donnent envie de revenir. Service rapide malgré la file.',
        '2026-07-03 20:25:00'
    ),
    (
        3,
        1,
        3,
        5,
        'Texture très crémeuse et saveurs bien équilibrées.',
        '2026-07-19 15:40:00'
    ),
    (
        4,
        2,
        2,
        5,
        'Une belle sélection de parfums et une ambiance de crèmerie de quartier.',
        '2026-06-21 18:50:00'
    ),
    (
        5,
        2,
        4,
        4,
        'Le cornet était généreux et le sorbet bien fruité.',
        '2026-07-11 14:15:00'
    ),
    (
        6,
        3,
        1,
        5,
        'Le tourbillon végane était gourmand et la terrasse très agréable.',
        '2026-06-28 20:05:00'
    ),
    (
        7,
        3,
        3,
        4,
        'J''ai aimé pouvoir choisir une option sans produits laitiers.',
        '2026-07-08 17:35:00'
    ),
    (
        8,
        3,
        4,
        5,
        'Le mélange pistache sucré-salé était excellent.',
        '2026-07-24 21:00:00'
    ),
    (
        9,
        4,
        1,
        4,
        'Des garnitures originales et une présentation très colorée.',
        '2026-07-01 16:45:00'
    ),
    (
        10,
        4,
        2,
        5,
        'Un arrêt amusant sur le Plateau, avec beaucoup de combinaisons possibles.',
        '2026-07-27 19:30:00'
    ),
    (
        11,
        5,
        1,
        5,
        'Une texture très onctueuse et des parfums végétaliens qui ne manquent pas de caractère.',
        '2026-06-16 18:20:00'
    ),
    (
        12,
        5,
        2,
        4,
        'Les parfums étaient bien équilibrés et le service efficace malgré l''achalandage.',
        '2026-07-06 20:10:00'
    ),
    (
        13,
        6,
        2,
        5,
        'Crème glacée riche et crémeuse, avec des saveurs assez originales pour donner envie de revenir.',
        '2026-06-18 19:05:00'
    ),
    (
        14,
        6,
        3,
        4,
        'J''ai beaucoup aimé le parfum végétalien et l''ambiance simple de la boutique.',
        '2026-07-09 16:35:00'
    ),
    (
        15,
        7,
        1,
        5,
        'Le sorbet était très fruité et la sélection sans produits laitiers vraiment intéressante.',
        '2026-06-20 17:50:00'
    ),
    (
        16,
        7,
        4,
        4,
        'De belles saveurs de saison et une texture réussie du début à la fin.',
        '2026-07-12 20:25:00'
    ),
    (
        17,
        8,
        2,
        4,
        'Les garnitures maison ajoutaient juste assez de croquant sans masquer la crème glacée.',
        '2026-06-22 19:40:00'
    ),
    (
        18,
        8,
        4,
        5,
        'Un choix de parfums créatif et un cornet généreux. Très belle découverte à Regina.',
        '2026-07-14 18:15:00'
    ),
    (
        19,
        9,
        1,
        5,
        'Une crème glacée dense et savoureuse, avec plusieurs choix intéressants sans produits laitiers.',
        '2026-06-24 20:30:00'
    ),
    (
        20,
        9,
        3,
        4,
        'Les parfums sortent de l''ordinaire et la portion était parfaite pour une promenade dans Osborne Village.',
        '2026-07-16 15:55:00'
    ),
    (
        21,
        10,
        2,
        5,
        'La texture custard est particulièrement soyeuse et les parfums sont précis sans être trop sucrés.',
        '2026-06-26 18:45:00'
    ),
    (
        22,
        10,
        4,
        4,
        'Petit menu bien pensé et saveurs très gourmandes. Le cornet était aussi excellent.',
        '2026-07-18 20:05:00'
    ),
    (
        23,
        11,
        1,
        5,
        'Des associations de saveurs originales et un cornet gaufré qui vaut vraiment le détour.',
        '2026-06-29 19:20:00'
    ),
    (
        24,
        11,
        3,
        5,
        'Le parfum végétalien était crémeux, équilibré et différent de tout ce que j''avais goûté ailleurs.',
        '2026-07-20 17:10:00'
    ),
    (
        25,
        12,
        1,
        4,
        'Gelato lisse et parfumé, parfait après une promenade dans le Vieux-Québec.',
        '2026-07-02 14:35:00'
    ),
    (
        26,
        12,
        4,
        5,
        'Le sorbet était vif et fruité, tandis que le gelato avait une texture impeccable.',
        '2026-07-22 19:50:00'
    ),
    (
        27,
        13,
        2,
        5,
        'La molle maison était légère et savoureuse, avec beaucoup de choix pour différents régimes.',
        '2026-07-04 18:00:00'
    ),
    (
        28,
        13,
        3,
        4,
        'Une belle variété de parfums et des indications alimentaires faciles à comprendre.',
        '2026-07-23 16:25:00'
    ),
    (
        29,
        14,
        3,
        5,
        'Une excellente glace maison, servie généreusement dans une ambiance de quartier.',
        '2026-07-05 20:15:00'
    ),
    (
        30,
        14,
        4,
        4,
        'Le sorbet goûtait vraiment le fruit et la sélection changeante était très tentante.',
        '2026-07-25 15:30:00'
    ),
    (
        31,
        15,
        1,
        4,
        'Amusant de voir la crème glacée préparée sur commande, et le résultat était bien crémeux.',
        '2026-07-07 17:45:00'
    ),
    (
        32,
        15,
        4,
        5,
        'Une expérience originale à Charlottetown, avec des ingrédients frais et une belle présentation.',
        '2026-07-26 19:05:00'
    ),
    (
        33,
        16,
        1,
        5,
        'Les saveurs inspirées de Terre-Neuve donnent beaucoup de personnalité à chaque boule.',
        '2026-07-10 18:30:00'
    ),
    (
        34,
        16,
        2,
        4,
        'Crème glacée artisanale très réussie et emplacement pratique pour une pause sur Water Street.',
        '2026-07-28 16:50:00'
    );

insert into favorites(user_id, shop_id, created)
values
    (1, 1, '2026-06-14 19:15:00'),
    (1, 3, '2026-06-28 20:10:00'),
    (2, 2, '2026-06-21 18:55:00'),
    (2, 4, '2026-07-27 19:35:00'),
    (3, 1, '2026-07-19 15:45:00'),
    (4, 3, '2026-07-24 21:05:00'),
    (1, 7, '2026-06-20 17:55:00'),
    (1, 11, '2026-06-29 19:25:00'),
    (1, 16, '2026-07-10 18:35:00'),
    (2, 6, '2026-06-18 19:10:00'),
    (2, 10, '2026-06-26 18:50:00'),
    (2, 13, '2026-07-04 18:05:00'),
    (3, 8, '2026-07-14 18:20:00'),
    (3, 12, '2026-07-22 19:55:00'),
    (3, 14, '2026-07-05 20:20:00'),
    (4, 9, '2026-07-16 16:00:00'),
    (4, 15, '2026-07-26 19:10:00'),
    (4, 16, '2026-07-28 16:55:00');

commit;
