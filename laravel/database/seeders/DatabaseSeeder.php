<?php

namespace Database\Seeders;

use App\Models\Tenant;
use App\Models\User;
use App\Models\Vehiculo;
use App\Support\TenantActual;
use Illuminate\Database\Seeder;
use RuntimeException;

class DatabaseSeeder extends Seeder
{
    public function run(): void
    {
        $clave = config('demo.password') ?: throw new RuntimeException('Defina DEMO_PASSWORD en .env');

        foreach (['autotech' => 'AutoTech SIGO', 'pacifico' => 'Taller Pacífico'] as $slug => $nombre) {
            $tenant = Tenant::firstOrCreate(['slug' => $slug], ['nombre' => $nombre]);
            foreach (['admin', 'recepcion', 'mecanico'] as $rol) {
                User::firstOrCreate(
                    ['tenant_id' => $tenant->id, 'email' => "$rol@$slug.test"],
                    ['name' => ucfirst($rol), 'password' => $clave, 'rol' => $rol],
                );
            }
            app(TenantActual::class)->id = $tenant->id;
            Vehiculo::firstOrCreate(['placa' => $slug === 'autotech' ? 'PBA-1234' : 'GYE-2201'], [
                'marca' => 'Chevrolet', 'modelo' => 'D-Max',
                'cliente_nombre' => 'Cliente Demo', 'cliente_email' => "cliente@$slug.test",
            ]);
            app(TenantActual::class)->id = null;
        }
    }
}
