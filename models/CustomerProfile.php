<?php

namespace App\Models;

use App\Models\CRUD;

class CustomerProfile extends CRUD {
    protected $table = 'customer_profiles';
    protected $primaryKey = 'id';
    protected $fillable = ['user_id', 'phone', 'address', 'birth_date', 'city_id', 'postal_code'];
}