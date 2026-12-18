<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        if (! Schema::hasColumn('recharges', 'whmcs_reference')) {
            Schema::table('recharges', function (Blueprint $table) {
                $table->string('whmcs_reference', 191)->nullable()->unique();
            });
        }
    }

    public function down(): void
    {
        if (Schema::hasColumn('recharges', 'whmcs_reference')) {
            Schema::table('recharges', function (Blueprint $table) {
                $table->dropUnique(['whmcs_reference']);
                $table->dropColumn('whmcs_reference');
            });
        }
    }
};
