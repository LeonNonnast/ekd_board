// Loaded only from the public landing route; no global animation state.
export async function animateLanding(root: HTMLElement) {
  const { gsap } = await import("gsap");
  const { ScrollTrigger } = await import("gsap/ScrollTrigger");
  gsap.registerPlugin(ScrollTrigger);
  const media = gsap.matchMedia();
  media.add("(prefers-reduced-motion: no-preference)", () => {
    const context = gsap.context(() => {
      gsap.from(".scene-copy", {
        y: 24,
        opacity: 0,
        duration: 0.9,
        clearProps: "all",
      });
      gsap.from(".energy-diagram", {
        rotation: -3,
        scale: 0.94,
        scrollTrigger: {
          trigger: root,
          start: "top top",
          end: "bottom bottom",
          scrub: 1,
        },
      });
      gsap.to(".flow", {
        strokeDashoffset: -60,
        duration: 1.8,
        repeat: -1,
        ease: "none",
      });
      gsap.utils.toArray<HTMLElement>(".reveal").forEach((el) => {
        gsap.from(el, {
          y: 25,
          opacity: 0,
          duration: 0.6,
          clearProps: "all",
          scrollTrigger: { trigger: el, start: "top 90%", once: true },
        });
      });
    }, root);
    return () => context.revert();
  });
  return () => media.revert();
}
