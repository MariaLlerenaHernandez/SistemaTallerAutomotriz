<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

/** Orden de servicio del taller. */
class Pedido extends Model
{
    use PerteneceATenant;

    public const TRANSICIONES = [
        'ingresado' => ['en_diagnostico', 'cancelado'],
        'en_diagnostico' => ['en_reparacion', 'cancelado'],
        'en_reparacion' => ['listo_entrega', 'cancelado'],
        'listo_entrega' => ['entregado'],
        'entregado' => [],
        'cancelado' => [],
    ];

    protected $fillable = ['vehiculo_id', 'motivo', 'estado', 'total', 'pdf_path', 'notificado_en'];

    protected function casts(): array
    {
        return ['total' => 'decimal:2', 'notificado_en' => 'datetime'];
    }

    public function items()
    {
        return $this->hasMany(PedidoItem::class);
    }

    public function vehiculo()
    {
        return $this->belongsTo(Vehiculo::class);
    }
}
