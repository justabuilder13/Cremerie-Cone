<?php

use App\Routes\Route;

Route::get('/', 'HomeController@index');
Route::get('/shops/{id}', 'ShopController@show');

Route::get('/login', 'AuthController@create');
Route::post('/login', 'AuthController@store');
Route::post('/logout', 'AuthController@delete');

Route::get('/register', 'UserController@create');
Route::post('/register', 'UserController@store');

Route::get('/api/stores', 'ApiController@stores');

Route::dispatch();