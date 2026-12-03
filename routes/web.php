<?php

use App\Routes\Route;

Route::get('/', 'HomeController@index');
Route::get('/shops/{id}', 'ShopController@show');
Route::get('/login', 'AuthController@create');

Route::get('/api/stores', 'ApiController@stores');

Route::dispatch();