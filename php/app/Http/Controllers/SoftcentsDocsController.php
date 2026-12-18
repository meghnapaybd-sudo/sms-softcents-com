<?php

namespace App\Http\Controllers;

use App\Http\Controllers\Controller;
use Illuminate\Http\Request;

class SoftcentsDocsController extends Controller
{
    public function index()
    {
        return view('users.documentation.index');
    }

    public function integrations()
    {
        return view('web.integrations');
    }

    public function bulksmsbdDoc()
    {
        return view('web.bulksms-api-bangladesh');
    }

    public function smspanelDoc()
    {
        return view('web.smspanel-api-bangladesh');
    }

    public function swagger()
    {
        return view('web.swagger');
    }

    public function openapiJson()
    {
        $path = public_path('assets/swagger/openapi.json');
        if (file_exists($path)) {
            return response()->file($path, [
                'Content-Type' => 'application/json',
                'Access-Control-Allow-Origin' => '*',
            ]);
        }
        abort(404, 'OpenAPI specification not found');
    }

    public function smspanelSwaggerJson()
    {
        $path = public_path('assets/swagger/smspanel-swagger.json');
        if (file_exists($path)) {
            return response()->file($path, [
                'Content-Type' => 'application/json',
                'Access-Control-Allow-Origin' => '*',
            ]);
        }
        abort(404, 'SMSPanel Swagger specification not found');
    }

    public function downloadModule($type)
    {
        $allowed = [
            'wordpress'    => 'softcents-sms-wordpress.zip',
            'woocommerce'  => 'softcents-sms-wordpress.zip',
            'whmcs'        => 'softcents-sms-whmcs.zip',
            'whmcs-provisioning' => 'softcents-sms-whmcs-provisioning.zip',
            'shopify'      => 'softcents-sms-shopify.zip',
            'hubspot'      => 'softcents-sms-hubspot.zip',
            'zohocrm'      => 'softcents-sms-zohocrm.zip',
            'perfex'       => 'softcents-sms-perfex-crm.zip',
            'googlesheets' => 'softcents-sms-googlesheets.zip',
            'zapier'       => 'softcents-sms-zapier.zip',
            'pabbly'       => 'softcents-sms-pabbly.zip',
            'make'         => 'softcents-sms-make.zip',
            'n8n'          => 'softcents-sms-n8n.zip',
            'odoo'         => 'softcents-sms-odoo.zip',
            'freshdesk'    => 'softcents-sms-freshdesk.zip',
            'tallyprime'   => 'softcents-sms-tallyprime.zip',
            'rise'         => 'softcents-sms-rise-crm.zip',
            'moodle'       => 'softcents-sms-moodle.zip',
            'bulksmsbd'    => 'softcents-bulksmsbd-compatibility.zip',
            'bulksmsbd-compatibility' => 'softcents-bulksmsbd-compatibility.zip',
            'smspanel'     => 'softcents-smspanel-compatibility.zip',
            'smspanel-compatibility' => 'softcents-smspanel-compatibility.zip',
        ];

        if (!isset($allowed[$type])) {
            abort(404, 'Module not found');
        }

        $filePath = public_path('downloads/modules/' . $allowed[$type]);
        if (file_exists($filePath)) {
            return response()->download($filePath, $allowed[$type]);
        }

        abort(404, 'Module file missing');
    }

    public function downloadSdk($type)
    {
        $allowed = [
            'php'     => 'softcents-sms-php-sdk.zip',
            'laravel' => 'softcents-sms-laravel-sdk.zip',
            'nodejs'  => 'softcents-sms-nodejs-sdk.zip',
            'python'  => 'softcents-sms-python-sdk.zip',
            'go'      => 'softcents-sms-go-sdk.zip',
            'java'    => 'softcents-sms-java-sdk.zip',
            'dotnet'  => 'softcents-sms-dotnet-sdk.zip',
            'ruby'    => 'softcents-sms-ruby-sdk.zip',
        ];

        if (!isset($allowed[$type])) {
            abort(404, 'SDK not found');
        }

        $filePath = public_path('downloads/sdks/' . $allowed[$type]);
        if (file_exists($filePath)) {
            return response()->download($filePath, $allowed[$type]);
        }

        abort(404, 'SDK file missing');
    }

    public function downloadExtension($browser)
    {
        $allowed = [
            'chrome'  => 'softcents-sms-chrome-extension.zip',
            'firefox' => 'softcents-sms-firefox-extension.zip',
            'brave'   => 'softcents-sms-brave-extension.zip',
            'edge'    => 'softcents-sms-edge-extension.zip',
        ];

        if (!isset($allowed[$browser])) {
            abort(404, 'Extension not found');
        }

        $filePath = public_path('downloads/extensions/' . $allowed[$browser]);
        if (file_exists($filePath)) {
            return response()->download($filePath, $allowed[$browser]);
        }

        abort(404, 'Extension file missing');
    }
}
