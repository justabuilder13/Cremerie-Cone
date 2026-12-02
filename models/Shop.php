<?php

namespace App\Models;

use App\Models\CRUD;

class Shop extends CRUD {
    protected $table = 'shops';
    protected $primaryKey = 'id';
}