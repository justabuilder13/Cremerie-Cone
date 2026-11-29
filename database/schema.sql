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

create table if not exists customer_profiles(
    id integer primary key,
    user_id integer not null unique,
    phone text,
    address text,
    birth_date date,
    city_id integer,
    postal_code text,
    foreign key(user_id) references users(id) on delete cascade,
    foreign key(city_id) references cities(id) on delete set null
);

create table if not exists products(
    id integer primary key,
    shop_id integer not null,
    name text not null,
    price decimal(10,2) not null check(typeof(price) in ('integer', 'real') and price >= 0),
    foreign key(shop_id) references shops(id) on delete restrict
);

create table if not exists orders(
    id integer primary key,
    user_id integer not null,
    order_number text not null unique,
    status text not null default 'pending' check(status in ('pending', 'confirmed', 'completed', 'cancelled')),
    created datetime not null default (current_timestamp),
    foreign key(user_id) references users(id) on delete restrict
);

create table if not exists order_items(
    order_id integer not null,
    product_id integer not null,
    quantity integer not null check(typeof(quantity) = 'integer' and quantity > 0),
    unit_price decimal(10,2) not null check(typeof(unit_price) in ('integer', 'real') and unit_price >= 0),
    primary key(order_id, product_id),
    foreign key(order_id) references orders(id) on delete cascade,
    foreign key(product_id) references products(id) on delete restrict
);

create index if not exists idx_products_shop_id on products(shop_id);
create index if not exists idx_orders_user_id on orders(user_id);
create index if not exists idx_order_items_product_id on order_items(product_id);
