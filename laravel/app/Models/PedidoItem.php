<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class PedidoItem extends Model
{
    use PerteneceATenant;

    protected $fillable = ['descripcion', 'cantidad', 'precio_unitario'];
}
