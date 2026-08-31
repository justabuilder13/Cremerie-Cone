create table if not exists users(
    id integer primary key,
    name text not null,
    email text not null unique,
    hashed_password text not null,
    created datetime not null default (current_timestamp)
);

create table if not exists shops(
    id integer primary key,
    owner_user_id integer,
    name text not null,
    description text not null default (''),
    street_address text not null,
    city_id integer not null,
    created datetime not null default (current_timestamp),
    foreign key(owner_user_id) references users(id) on delete set null,
    foreign key(city_id) references cities(id)
);

create table if not exists categories(
    id integer primary key,
    name text not null unique
);

insert or ignore into categories(id, name)
values
    (1, 'Crème glacée'),
    (2, 'Gelato'),
    (3, 'Molle'),
    (4, 'Yogourt glacé'),
    (5, 'Sorbet'),
    (6, 'Roulée'),
    (7, 'Kulfi'),
    (8, 'Paletas'),
    (9, 'Granita'),
    (10, 'Végane'),
    (11, 'Sans produits laitiers'),
    (12, 'Sans gluten'),
    (13, 'Sans noix');

create table if not exists shop_categories(
    shop_id integer not null,
    category_id integer not null,
    primary key(shop_id, category_id),
    foreign key(shop_id) references shops(id) on delete cascade,
    foreign key(category_id) references categories(id) on delete cascade
);

create table if not exists shop_images(
    id integer primary key,
    shop_id integer not null,
    url text not null,
    caption text not null default (''),
    foreign key(shop_id) references shops(id) on delete cascade
);

create table if not exists reviews(
    id integer primary key,
    shop_id integer not null,
    user_id integer not null,
    rating integer not null,
    text text not null default (''),
    created datetime not null default (current_timestamp),
    unique(shop_id, user_id),
    foreign key(shop_id) references shops(id) on delete cascade,
    foreign key(user_id) references users(id) on delete cascade
);

create table if not exists favorites(
    user_id integer not null,
    shop_id integer not null,
    created datetime not null default (current_timestamp),
    primary key(user_id, shop_id),
    foreign key(user_id) references users(id) on delete cascade,
    foreign key(shop_id) references shops(id) on delete cascade
);
