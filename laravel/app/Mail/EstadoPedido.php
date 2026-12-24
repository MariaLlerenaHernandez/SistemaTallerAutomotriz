<?php

namespace App\Mail;

use App\Models\Pedido;
use Illuminate\Mail\Mailable;
use Illuminate\Mail\Mailables\Content;
use Illuminate\Mail\Mailables\Envelope;

class EstadoPedido extends Mailable
{
    public function __construct(public Pedido $pedido) {}

    public function envelope(): Envelope
    {
        return new Envelope(subject: "Orden #{$this->pedido->id}: {$this->pedido->estado}");
    }

    public function content(): Content
    {
        return new Content(htmlString: '<p>Su vehículo '.e($this->pedido->vehiculo->placa).' está en estado <b>'.e($this->pedido->estado).'</b>.</p>');
    }
}
