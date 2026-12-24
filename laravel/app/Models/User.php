<?php

namespace App\Models;

use Illuminate\Foundation\Auth\User as Authenticatable;
use Laravel\Sanctum\HasApiTokens;

// Sin scope global: Sanctum necesita cargar al usuario antes de conocer el tenant.
class User extends Authenticatable
{
    use HasApiTokens;

    protected $fillable = ['tenant_id', 'name', 'email', 'password', 'rol'];

    protected $hidden = ['password', 'remember_token'];

    protected function casts(): array
    {
        return ['password' => 'hashed'];
    }
}
