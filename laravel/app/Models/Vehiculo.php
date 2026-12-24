<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Vehiculo extends Model
{
    use PerteneceATenant;

    protected $fillable = ['placa', 'marca', 'modelo', 'cliente_nombre', 'cliente_email'];
}
