type JsonObject = Record<string, unknown>;

interface BeginResponse {
    token: string;
    options: { publicKey: JsonObject };
}

interface FinishResponse {
    redirect?: string;
}

export interface CreatePasskeyOptions {
    optionsUrl: string;
    finishUrl: string;
    name: string;
}

function csrfToken() {
    return document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content ?? '';
}

async function requestJSON<T>(url: string, method: string, body?: unknown): Promise<T> {
    const response = await fetch(url, {
        method,
        credentials: 'same-origin',
        headers: {
            Accept: 'application/json',
            'Content-Type': 'application/json',
            'X-CSRF-TOKEN': csrfToken(),
        },
        body: body === undefined ? undefined : JSON.stringify(body),
    });

    let payload: unknown = null;
    try {
        payload = await response.json();
    } catch {
        payload = null;
    }

    if (!response.ok) {
        const message =
            payload &&
            typeof payload === 'object' &&
            'message' in payload &&
            typeof payload.message === 'string' &&
            payload.message
                ? payload.message
                : 'No se pudo completar la operación.';
        throw new Error(message);
    }

    return payload as T;
}

function base64urlToBuffer(value: string): ArrayBuffer {
    const base64 = value.replace(/-/g, '+').replace(/_/g, '/');
    const padded = base64.padEnd(Math.ceil(base64.length / 4) * 4, '=');
    const binary = atob(padded);
    const bytes = new Uint8Array(binary.length);
    for (let index = 0; index < binary.length; index++) {
        bytes[index] = binary.charCodeAt(index);
    }
    return bytes.buffer;
}

function bufferToBase64url(value: ArrayBuffer): string {
    const bytes = new Uint8Array(value);
    let binary = '';
    for (let index = 0; index < bytes.length; index++) {
        binary += String.fromCharCode(bytes[index]);
    }
    return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '');
}

function creationOptionsFromJSON(publicKey: JsonObject): PublicKeyCredentialCreationOptions {
    const options = structuredClone(publicKey) as Record<string, any>;
    options.challenge = base64urlToBuffer(String(options.challenge));
    options.user = { ...options.user, id: base64urlToBuffer(String(options.user.id)) };
    if (Array.isArray(options.excludeCredentials)) {
        options.excludeCredentials = options.excludeCredentials.map((item: Record<string, unknown>) => ({
            ...item,
            id: base64urlToBuffer(String(item.id)),
        }));
    }
    return options as PublicKeyCredentialCreationOptions;
}

function requestOptionsFromJSON(publicKey: JsonObject): PublicKeyCredentialRequestOptions {
    const options = structuredClone(publicKey) as Record<string, any>;
    options.challenge = base64urlToBuffer(String(options.challenge));
    if (Array.isArray(options.allowCredentials)) {
        options.allowCredentials = options.allowCredentials.map((item: Record<string, unknown>) => ({
            ...item,
            id: base64urlToBuffer(String(item.id)),
        }));
    }
    return options as PublicKeyCredentialRequestOptions;
}

function serializeCredential(credential: PublicKeyCredential): Record<string, unknown> {
    const serialized: Record<string, unknown> = {
        id: credential.id,
        rawId: bufferToBase64url(credential.rawId),
        type: credential.type,
        clientExtensionResults: credential.getClientExtensionResults(),
    };
    if (credential.authenticatorAttachment) {
        serialized.authenticatorAttachment = credential.authenticatorAttachment;
    }

    const response = credential.response;
    if ('attestationObject' in response) {
        const attestation = response as AuthenticatorAttestationResponse;
        serialized.response = {
            clientDataJSON: bufferToBase64url(attestation.clientDataJSON),
            attestationObject: bufferToBase64url(attestation.attestationObject),
            transports: attestation.getTransports(),
        };
    } else {
        const assertion = response as AuthenticatorAssertionResponse;
        serialized.response = {
            clientDataJSON: bufferToBase64url(assertion.clientDataJSON),
            authenticatorData: bufferToBase64url(assertion.authenticatorData),
            signature: bufferToBase64url(assertion.signature),
            ...(assertion.userHandle ? { userHandle: bufferToBase64url(assertion.userHandle) } : {}),
        };
    }

    return serialized;
}

function explainError(error: unknown): Error {
    if (error instanceof Error) {
        if (error.name === 'NotAllowedError') {
            return new Error('Se canceló o no se pudo usar la passkey.');
        }
        if (error.name === 'InvalidStateError' || error.name === 'NotSupportedError') {
            return new Error(
                'Este navegador no pudo usar una passkey en este dispositivo. Probá con Face ID, Touch ID o una llave de seguridad.',
            );
        }
        return error;
    }
    return new Error('No se pudo completar la operación.');
}

function requireWebAuthn() {
    if (typeof window === 'undefined' || !('PublicKeyCredential' in window) || !navigator.credentials) {
        throw new Error('Este navegador no admite passkeys.');
    }
}

export async function createPasskey({ optionsUrl, finishUrl, name }: CreatePasskeyOptions): Promise<FinishResponse> {
    requireWebAuthn();
    try {
        const begin = await requestJSON<BeginResponse>(optionsUrl, 'POST', {});
        const credential = await navigator.credentials.create({
            publicKey: creationOptionsFromJSON(begin.options.publicKey),
        });
        if (!credential) {
            throw new Error('No se creó la passkey.');
        }
        return await requestJSON<FinishResponse>(finishUrl, 'POST', {
            token: begin.token,
            name,
            credential: serializeCredential(credential as PublicKeyCredential),
        });
    } catch (error) {
        throw explainError(error);
    }
}

export async function enterWithPasskey(): Promise<FinishResponse> {
    requireWebAuthn();
    try {
        const begin = await requestJSON<BeginResponse>('/entrar/opciones', 'POST', {});
        const credential = await navigator.credentials.get({
            publicKey: requestOptionsFromJSON(begin.options.publicKey),
        });
        if (!credential) {
            throw new Error('No se pudo entrar.');
        }
        return await requestJSON<FinishResponse>('/entrar/verificar', 'POST', {
            token: begin.token,
            credential: serializeCredential(credential as PublicKeyCredential),
        });
    } catch (error) {
        throw explainError(error);
    }
}

export async function deletePasskey(id: number): Promise<void> {
    await requestJSON(`/ajustes/passkeys/${id}`, 'DELETE');
}

export function errorMessage(error: unknown): string {
    return error instanceof Error ? error.message : 'No se pudo completar la operación.';
}
