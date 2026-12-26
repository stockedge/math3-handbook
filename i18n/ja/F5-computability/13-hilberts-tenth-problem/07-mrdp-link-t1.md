---
title: 「リンク: ペルの方程式」
---

## T1 のペルの方程式 {#sec:mrdp-link-pell link=T1}

このセクションは、この章を T1 (@def:pell-equation) の [[pell-equation|ペルの方程式]] にリンクしており、ボリュームの残りの部分はそれに依存しません。 T1 は、正方形ではないすべての $d \ge 2$ について $x^2 - d y^2 = 1$ を解きます。 @thm:pell-all-solutions により、整数解は $x + y \sqrt{d} = \pm \varepsilon^n$、$n \in \mathbb{Z}$ とのペアになります。ここで、$\varepsilon = x_1 + y_1 \sqrt{d}$ は基本解 (@def:pell-fundamental)、つまり $y_1$ が最小の正の解です。 $d = a^2 - 1$ の場合、$y = 1$ ではすでに $x^2 = a^2$ が得られるため、その解決策は $(a, 1)$ になります。 $\mathbb{N}$ の解は $\varepsilon^n$ と $n \ge 0$ であるため、@thm:mrdp-pell-solutions は T1 の定理の $d = a^2 - 1$ の場合になります。 @sec:mrdp-pellと$m = 1$の加算式は、$(x_1, y_1) = (a, 1)$と@prop:pell-recurrenceとなります。

$d = a^2 - 1$ の場合は、基本的な解が $a$ の多項式であり、@prop:mrdp-congruences のパート 2 で剰余を維持しながら $a$ を変更できるため、証明に適しています。一般的な $d$ の場合、T1 は連分数によって基本解を求めます。

T1 第 9 章では、[[ディオファントス方程式|ディオファントス方程式]] を、因数分解、合同、サイズ、降下によって一度に 1 つの族ごとに扱います。 @thm:mrdp-tenth さんは、単一の方法ですべてを決定できるわけではないため、これは避けられないと述べています。


## その他のリング {#sec:mrdp-link-rings link=T1}

$\mathbb{Z}$ に関する問題は、@sec:mrdp-problem による $\mathbb{N}$ に関する問題と同じです。 $\mathbb{Q}$ については、2026 年 12 月の時点で査読済みの回答は知られていません。2026 年 10 月 6 日付の OpenAI のプレプリントでは、$\mathbb{Q}$ または [@openai2026aa] を超えるアルゴリズムは存在せず、この章では使用していないと主張しています。 Julia Robinson は、$\mathbb{Z}$ が一次公式 [@robinson1949] によって体 $\mathbb{Q}$ で定義可能であるため、$\mathbb{Q}$ の完全な一次理論は決定不可能であることを示しました (@prop:ginc-robinson-q)。彼女の式は普遍的な量化子を使用しているため、$\mathbb{Q}$ における $\mathbb{Z}$ のディオファントスの定義は得られません。数値フィールドの整数のリングに関して、コイマンスとパガーノは 2024 年にアルゴリズムが存在しないことを証明し、すべての無限のリングが $\mathbb{Z}$ [@koymanspagano2024] 上で有限に生成されることを証明しました。 Alpöge、Bhargava、Ho、Shnidman は、整数の環 [@alpogebhargavahoshnidman2025] について独立した証明を行いました。
