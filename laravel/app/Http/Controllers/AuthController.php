<?php

namespace App\Http\Controllers;

use App\Models\Tenant;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Hash;

class AuthController
{
    public function login(Request $request)
    {
        $d = $request->validate([
            'tenant' => 'required|string',
            'email' => 'required|email',
            'password' => 'required|string',
        ]);
        $tenant = Tenant::where('slug', $d['tenant'])->first();
        $user = $tenant ? User::where('tenant_id', $tenant->id)->where('email', $d['email'])->first() : null;
        abort_unless($user && Hash::check($d['password'], $user->password), 401, 'Credenciales incorrectas');

        return [
            'token' => $user->createToken('api', ['*'], now()->addHours(config('sanctum.horas')))->plainTextToken,
            'usuario' => $user,
            'tenant' => $tenant->only('slug', 'nombre'),
        ];
    }

    public function logout(Request $request)
    {
        $request->user()->currentAccessToken()->delete();

        return response()->noContent();
    }
}
