import { notFound } from "next/navigation";

import { legalDocs } from "@/lib/legal-docs";

export function generateStaticParams() {
    return Object.keys(legalDocs).map((slug) => ({ slug }));
}

export default async function TermsPage({ params }: { params: Promise<{ slug: string }> }) {
    const { slug } = await params;
    const doc = legalDocs[slug];
    if (!doc) notFound();

    return (
        <main className="h-full overflow-y-auto px-6 py-10">
            <article className="mx-auto max-w-4xl">
                <div className="mb-8 border-b border-[#b7dce5]/70 pb-8 dark:border-[#38546a]/80">
                    <p className="mb-3 text-sm text-[#5d7284] dark:text-[#b6cbd7]">更新日期：{doc.updatedAt}</p>
                    <h1 className="text-4xl font-semibold tracking-normal text-[#16394d] dark:text-[#edfaff]">{doc.title}</h1>
                    <p className="mt-4 max-w-3xl text-base leading-8 text-[#5d7284] dark:text-[#b6cbd7]">{doc.description}</p>
                </div>

                <div className="space-y-8 pb-14">
                    {doc.sections.map((section, index) => (
                        <section key={section.title} className="rounded-lg border border-[#c6e6e3]/80 bg-white/58 p-6 shadow-[0_18px_50px_rgba(70,139,164,0.08)] backdrop-blur dark:border-[#38546a]/80 dark:bg-[#182b3f]/72">
                            <h2 className="text-xl font-semibold text-[#16394d] dark:text-[#edfaff]">
                                {index + 1}. {section.title}
                            </h2>
                            <div className="mt-4 space-y-3 text-sm leading-7 text-[#4f6678] dark:text-[#c2d3de]">
                                {section.paragraphs.map((paragraph) => (
                                    <p key={paragraph}>{paragraph}</p>
                                ))}
                            </div>
                        </section>
                    ))}
                </div>
            </article>
        </main>
    );
}
