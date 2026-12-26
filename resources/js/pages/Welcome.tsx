interface Props {
    name: string;
}

export default function Welcome({ name }: Props) {
    return (
        <main className="flex min-h-screen items-center justify-center">
            <h1 className="text-2xl font-medium">{name}</h1>
        </main>
    );
}
