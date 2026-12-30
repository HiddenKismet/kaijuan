"""Rasterize the 开卷 book mark."""

from pathlib import Path

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parent
PAPER = (243, 240, 232, 255)
INK = (28, 28, 30, 255)


def cubic(p0, p1, p2, p3, n=32):
    pts = []
    for i in range(n + 1):
        t = i / n
        u = 1 - t
        x = u**3 * p0[0] + 3 * u**2 * t * p1[0] + 3 * u * t**2 * p2[0] + t**3 * p3[0]
        y = u**3 * p0[1] + 3 * u**2 * t * p1[1] + 3 * u * t**2 * p2[1] + t**3 * p3[1]
        pts.append((x, y))
    return pts


def page_points(side, scale, grow=0.0, dx=0.0, dy=0.0, zoom=1.0):
    """One leaf. side is -1 for the left page, 1 for the right."""

    def p(x, y):
        px = 128 + side * (x + grow)
        py = y + grow * 0.15
        px = 128 + (px - 128) * zoom
        py = 128 + (py - 128) * zoom
        return (px * scale + dx, py * scale + dy)

    outer_top = p(72, 74)
    spine_top = p(6.4, 66)
    spine_bot = p(6.4, 172)
    outer_bot = p(72, 188)
    pts = []
    pts += cubic(outer_top, p(66, 60), p(30, 58), spine_top)
    pts += cubic(spine_top, p(4.6, 94), p(4.6, 146), spine_bot)[1:]
    pts += cubic(spine_bot, p(30, 184), p(64, 196), outer_bot)[1:]
    pts += cubic(outer_bot, p(76, 166), p(76, 96), outer_top)[1:]
    return pts


def draw_rules(draw, side, scale):
    def p(x, y):
        return ((128 + side * x) * scale, y * scale)

    width = max(1, int(round(1.7 * scale)))
    color = (243, 240, 232, 235)
    for i, y in enumerate((98, 112, 126, 140)):
        draw.line([p(16, y), p(56 - i * 0.8, y + 1.1)], fill=color, width=width)


def render(size, rules):
    scale_px = 8 if size >= 48 else 16
    s = size * scale_px
    scale = s / 256.0
    zoom = 1.0 if size >= 48 else 1.22 if size >= 32 else 1.34
    img = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)
    radius = int(round(s * 56 / 256))
    draw.rounded_rectangle((0, 0, s - 1, s - 1), radius=radius, fill=PAPER)

    # Thickness: a rear leaf peeking past the outer and lower edge.
    for side, dx in ((-1, -2.4 * scale), (1, 2.4 * scale)):
        draw.polygon(page_points(side, scale, grow=1.6, dx=dx, dy=3.4 * scale, zoom=zoom), fill=INK)
    for side in (-1, 1):
        draw.polygon(page_points(side, scale, zoom=zoom), fill=INK)
        if rules:
            draw_rules(draw, side, scale)
    return img.resize((size, size), Image.Resampling.LANCZOS)


def draw_pixels(size, rows):
    img = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)
    radius = 3 if size <= 16 else 5
    draw.rounded_rectangle((0, 0, size - 1, size - 1), radius=radius, fill=PAPER)
    for y, row in enumerate(rows):
        for x, ch in enumerate(row):
            if ch == "#" and img.getpixel((x, y))[3] == 255:
                img.putpixel((x, y), INK)
    return img


def draw(size):
    if size == 16:
        return draw_pixels(
            16,
            [
                "................",
                "................",
                "................",
                "................",
                "...##......##...",
                "..###......###..",
                "..###......###..",
                "..###......###..",
                "..###......###..",
                "..###......###..",
                "..###......###..",
                "...##......##...",
                "................",
                "................",
                "................",
                "................",
            ],
        )
    if size == 24:
        return draw_pixels(
            24,
            [
                "........................",
                "........................",
                "........................",
                "........................",
                "........................",
                ".....####....####.......",
                "....#####....#####......",
                "....#####....#####......",
                "....#####....#####......",
                "....#####....#####......",
                "....#####....#####......",
                "....#####....#####......",
                "....#####....#####......",
                "....#####....#####......",
                ".....####....####.......",
                "........................",
                "........................",
                "........................",
                "........................",
                "........................",
                "........................",
                "........................",
                "........................",
                "........................",
            ],
        )
    return render(size, rules=size >= 48)


def main():
    sizes = [16, 24, 32, 48, 64, 128, 256]
    images = [draw(n) for n in sizes]
    images[-1].save(ROOT / "icon.png")
    images[-1].save(
        ROOT / "icon.ico",
        format="ICO",
        sizes=[(n, n) for n in sizes],
        append_images=images[:-1],
    )
    preview = ROOT.parent.parent / "build" / "shots"
    preview.mkdir(parents=True, exist_ok=True)
    images[-1].save(preview / "icon-fine-256.png")
    images[3].resize((192, 192), Image.Resampling.NEAREST).save(preview / "icon-fine-48.png")
    images[2].resize((192, 192), Image.Resampling.NEAREST).save(preview / "icon-fine-32.png")
    images[0].resize((192, 192), Image.Resampling.NEAREST).save(preview / "icon-fine-16.png")
    print("wrote", ROOT / "icon.png")


if __name__ == "__main__":
    main()
