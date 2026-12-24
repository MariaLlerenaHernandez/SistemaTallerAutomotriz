<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('tenants', function (Blueprint $t) {
            $t->id();
            $t->string('slug')->unique();
            $t->string('nombre');
            $t->timestamps();
        });
        Schema::create('users', function (Blueprint $t) {
            $t->id();
            $t->foreignId('tenant_id')->constrained();
            $t->string('name');
            $t->string('email');
            $t->string('password');
            $t->string('rol', 20);
            $t->rememberToken();
            $t->timestamps();
            $t->unique(['tenant_id', 'email']);
        });
        Schema::create('personal_access_tokens', function (Blueprint $t) {
            $t->id();
            $t->morphs('tokenable');
            $t->text('name');
            $t->string('token', 64)->unique();
            $t->text('abilities')->nullable();
            $t->timestamp('last_used_at')->nullable();
            $t->timestamp('expires_at')->nullable()->index();
            $t->timestamps();
        });
        Schema::create('vehiculos', function (Blueprint $t) {
            $t->id();
            $t->foreignId('tenant_id')->constrained();
            $t->string('placa', 12);
            $t->string('marca');
            $t->string('modelo');
            $t->string('cliente_nombre');
            $t->string('cliente_email');
            $t->timestamps();
            $t->unique(['tenant_id', 'placa']);
            $t->unique(['id', 'tenant_id']);
        });
        // Las llaves compuestas impiden en la BD referenciar filas de otro tenant.
        Schema::create('pedidos', function (Blueprint $t) {
            $t->id();
            $t->foreignId('tenant_id')->constrained();
            $t->unsignedBigInteger('vehiculo_id');
            $t->string('motivo', 500);
            $t->string('estado', 20)->index();
            $t->decimal('total', 12, 2);
            $t->string('pdf_path')->nullable();
            $t->timestamp('notificado_en')->nullable();
            $t->timestamps();
            $t->unique(['id', 'tenant_id']);
            $t->foreign(['vehiculo_id', 'tenant_id'])->references(['id', 'tenant_id'])->on('vehiculos');
        });
        Schema::create('pedido_items', function (Blueprint $t) {
            $t->id();
            $t->foreignId('tenant_id')->constrained();
            $t->unsignedBigInteger('pedido_id');
            $t->string('descripcion', 200);
            $t->unsignedInteger('cantidad');
            $t->decimal('precio_unitario', 10, 2);
            $t->timestamps();
            $t->foreign(['pedido_id', 'tenant_id'])->references(['id', 'tenant_id'])->on('pedidos')->cascadeOnDelete();
        });
        Schema::create('failed_jobs', function (Blueprint $t) {
            $t->id();
            $t->string('uuid')->unique();
            $t->text('connection');
            $t->text('queue');
            $t->longText('payload');
            $t->longText('exception');
            $t->timestamp('failed_at')->useCurrent();
        });
    }

    public function down(): void
    {
        foreach (['failed_jobs', 'pedido_items', 'pedidos', 'vehiculos', 'personal_access_tokens', 'users', 'tenants'] as $tabla) {
            Schema::dropIfExists($tabla);
        }
    }
};
