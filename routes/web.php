<?php

use App\Routes\Route;

Route::get('/', 'HomeController@index');
Route::get('/shops/{id}', 'ShopController@show');

// Gestion des crèmeries
Route::get('/shops/owned', 'ShopController@owned');
Route::get('/shops/create', 'ShopController@create');
Route::post('/shops/create', 'ShopController@store');
Route::get('/shops/{id}/edit', 'ShopController@edit');
Route::post('/shops/{id}/edit', 'ShopController@update');
Route::post('/shops/{id}/delete', 'ShopController@delete');

// Favoris
Route::get('/shops/favorites', 'FavoriteController@index');
Route::post('/shops/{id}/favorite', 'FavoriteController@store');
Route::post('/shops/{id}/favorite/delete', 'FavoriteController@delete');

// Avis
Route::post('/shops/{id}/reviews', 'ReviewController@store');

Route::get('/login', 'AuthController@create');
Route::post('/login', 'AuthController@store');
Route::post('/logout', 'AuthController@delete');

Route::get('/register', 'UserController@create');
Route::post('/register', 'UserController@store');

// Profil
Route::get('/account', 'AccountController@show');
Route::get('/account/edit', 'AccountController@edit');
Route::post('/account/edit', 'AccountController@update');

// Commandes
Route::get('/orders', 'OrderController@index');
Route::get('/orders/{id}', 'OrderController@show');

Route::get('/api/stores', 'ApiController@stores');
Route::post('/api/cities', 'ApiController@cities');
Route::post('/api/account/password/validate', 'AccountController@validatePassword');

Route::dispatch();
