---
title: アーベルカテゴリー
---

このセクションでは、アーベル圏を定義します。これは、すべての単型性がカーネルであり、すべての準同型がコーカーネルである、カーネルとコーカーネルを含む加法圏です。次に、各射はその共像とその像を通じて因数分解され、主定理はそれらの間の写像が同型であると述べています。これは要素のない最初の同型定理です。自由アーベル群とトポロジカル アーベル群は、アーベルではない加法的な圏を与えます。

## 定義

$\mathsf{Ab}$ では、単射準同型 $m \colon A \to B$ は商マップ $B \to B / m(A)$ のカーネルであり、全射準同型 $e \colon A \to C$ はそのカーネルを包含するコーカーネルです。 $\mathsf{Grp}$ では、最初のステートメントは失敗します。正規ではない部分群が含まれることは単型性ですが、それは準同型の核ではありません。

::: definition def:abc-abelian (アーベル圏)
**アーベル圏**は、次のような加法圏 $\mathcal{A}$ です。

1. $\mathcal{A}$ の各射にはカーネルとコーカーネルがあります。
2. $\mathcal{A}$ の各単型性はそのコーカーネルのカーネルであり、
3. $\mathcal{A}$ の各準同型は、そのカーネルのコカーネルです。
:::

::: lean def:abc-abelian
:::

単写性 $m$ が何らかの射法 $g$ のカーネルである場合、それはそのコカーネル $c$ のカーネルです。実際、$g m = 0$、したがって $g = v c$、および $c h = 0$ を含む各 $h$ は $g h = v c h = 0$ を満たすため、$h$ は $m$ を考慮します。したがって、条件 2 は、各単写像が何らかの射のカーネルであることを示しています。条件 2 と 3 は互いに双対であり、アーベル圏の反対はアーベル圏 (@def:cat-opposite) です。

アーベル圏では、モノとエピの両方である射は同型です。 $f \colon X \to Y$ をモノラルとエピとする。そのコーカーネル $c \colon Y \to C$ は $c f = 0 = 0 f$ を満たすため、$c = 0$ になります。コカーネルはエピであり、$1_C c = 0 = 0 c$ であるため、$1_C = 0$ と $C$ はゼロ オブジェクトであり、$c$ は射 $Y \to 0$ です。条件 2 により、$f$ は $Y \to 0$ のカーネルになります。 ID $1_Y$ は $Y \to 0$ の別のカーネルであるため、同型 $u$ の $f = 1_Y u$、および $f$ は同型です。 $\mathsf{Ring}$ では、包含 $\mathbb{Z} \to \mathbb{Q}$ はモノおよびエピであり、同型写像ではありませんが、$\mathsf{Ring}$ は加法的ではありません。

## コマージュとイメージ

$\mathcal{A}$ をカーネルとコーカーネルを含む加法カテゴリとし、$f \colon X \to Y$ にカーネル $k \colon \ker f \to X$ とコーカーネル $c \colon Y \to \operatorname{coker} f$ を持たせます。 $f$ の **coimage** は、$k$ のコカーネル $q \colon X \to \operatorname{coim} f$ です。 $f$ のイメージは、$c$ のカーネル $i \colon \operatorname{im} f \to Y$ です。 $f k = 0$ 以降、$f = f' q$ を持つ $f' \colon \operatorname{coim} f \to Y$ は 1 つだけ存在します。そうすると$c f' q = c f = 0$、$q$がエピなので$c f' = 0$になります。したがって、ちょうど 1 つの $\bar f \colon \operatorname{coim} f \to \operatorname{im} f$ に対して $f' = i \bar f$、そして
$$ f = i \, \bar f \, q . $$
@fig:abc-coimage-image は、この因数分解と有限巡回群間のマップを示しています。

::: figure fig:abc-coimage-image {fig=f6-abc-coimage-image width=0.95}
各射はその共像とその像によって因数分解され、アーベル圏ではそれらの間の写像は同型です。左: $f \colon A \to B$ の場合、coimage はカーネル $\ker f \to A$ の cokernel であり、image は cokernel $B \to \operatorname{coker} f$ のカーネルです。破線マップ $\bar f \colon \operatorname{coim} f \to \operatorname{im} f$ は、ダイアグラムを通勤させるユニークなマップです。右: $f \colon \mathbb{Z}/12 \to \mathbb{Z}/8$ と $f(x) = 2x$ のマップ。そのカーネル $\langle 4 \rangle = \{0, 4, 8\}$ には $3$ 要素があり、その coimage とそのイメージ $\langle 2 \rangle = \{0, 2, 4, 6\}$ にはそれぞれ $4$ 要素があり、その cokernel には $2$ があります。プログラムは、$f$ が適切に定義されていることを確認し、4 つのグループをリストし、$\bar f$ が $\langle 4 \rangle$ の $4$ 剰余類を $\langle 2 \rangle$ の $4$ 要素に 1 対 1 で送信していることを確認します。
:::

::: theorem thm:abc-coimage-image (コマージュとイメージ)
$\mathcal{A}$ を、各射がカーネルとコーカーネルを持つ加法範疇であるとします。したがって、写像 $\bar f \colon \operatorname{coim} f \to \operatorname{im} f$ が各射 $f$ の同型である場合、$\mathcal{A}$ は正確にアーベルです。
:::

::: proof
$\mathcal{A}$ をアーベル表記とし、上記の表記を使用します。まず、$f' = i \bar f$ がモノラルであることを示します。 @prop:abc-mono-kernel によって、$f' g = 0$ を持つ各 $g \colon W \to \operatorname{coim} f$ が $0$ であることを示すだけで十分です。 $e \colon \operatorname{coim} f \to E$ を $g$ のコアカーネルとします。 $f' g = 0$ なので、一部の $h \colon E \to Y$ に対して $f' = h e$ が得られます。複合 $e q$ はエピであるため、条件 3 により、そのカーネル $m \colon M \to X$ のコカーネルになります。現在は $f m = h e q m = 0$ なので、一部の $u$ および $q m = q k u = 0$ については $m = k u$ になります。したがって、$q$ は、$m$ のコーカーネル $e q$ を介して因数分解され、一部の $v \colon E \to \operatorname{coim} f$ については $q = v e q$ になります。 $q$はエピなので$v e = 1$。そうすると$e v e = e$、$e$がエピなので$e v = 1$になります。したがって、$e$ は同型写像であり、$e g = 0$ は $g = 0$ になります。

二重引数は、$\bar f q$ がエピであることを示しています。 $i \bar f$はモノラルなので$\bar f$はモノラル、$\bar f q$はエピなので$\bar f$はエピです。 @def:abc-abelian の後の発言で、$\bar f$ は同型です。

逆に、各 $\bar f$ が同型であると仮定し、$m \colon X \to Y$ をモノラルとします。 @prop:abc-mono-kernel のカーネルは $0 \to X$ です。 ID $1_X$ は $0 \to X$ のコカーネルであるため、$q = 1_X$ を取ることができます。次に、$m = i \bar m$ と $\bar m$ は同型です。 $i$ は $m$ のコーカーネル $c$ のカーネルであるため、$m = i \bar m$ も同様です。したがって、条件 2 が成り立ち、条件 3 は二重になります。
:::

::: lean thm:abc-coimage-image
:::

3 つの例が続きます。

1. *モジュール。* カテゴリ $\mathsf{Mod}_R$ はアーベル語であり、$\mathsf{Ab}$ および $\mathsf{Vect}_K$ も同様です。 $f$ の共像は $M / \ker f$、イメージはサブモジュール $f(M)$、$\bar f$ は第一同型定理 (@thm:modh-isomorphism-theorems) の同型です。 @exr:abc-prove-coimage はこれらの ID をチェックします。
2. *有限アーベル群。* 有限アーベル群はアーベル圏を形成します。有限グループ間のマップの $\mathsf{Ab}$ のカーネルとコーカーネルは有限であるため、完全なサブカテゴリには $\mathsf{Ab}$ のカーネルとコーカーネルが含まれ、マップ $\bar f$ は $\mathsf{Ab}$ のマップになります。有限に生成されたアーベル群と有限次元ベクトル空間は、同様にアーベル圏を形成します。
3. *関手圏。* 以下の @prop:abc-functor-category により、小圏からアーベル圏への関手がアーベル圏を形成します。

## アーベル関数ではない加法カテゴリ

カーネルとコーカーネルを含む加法カテゴリは、アーベル関数にならない可能性があります。 @fig:abc-not-abelian は、有限階数の自由アーベル群でその理由を示します。

::: figure fig:abc-not-abelian {fig=f6-abc-not-abelian width=0.9}
$\mathbb{Z}$ 上の $2$ による乗算は、有限階数の自由アーベル群の範疇における単型写像および準同型写像ですが、同型写像ではありません。左: マップ $2 \colon \mathbb{Z} \to \mathbb{Z}$ にはカーネル $0$ があります。 $\mathsf{Ab}$ 内のそのコーカーネルは $\mathbb{Z}/2$ ですが、これはフリーではなく、フリー グループ内のそのコーカーネルは $0$ です。右: $g, h \colon \mathbb{Z} \to \mathbb{Z}^n$ が $g \circ 2 = h \circ 2$ を満たす場合、$\mathbb{Z}^n$ の $2(g(1) - h(1)) = 0$、つまり $g = h$。プログラムは、$-3$ から $3$ までのエントリを含む、$\mathbb{Z}$ と $\mathbb{Z}^2$ の間のすべてのマップでモノとエピのテストをチェックします。このような各マップ $q$ と $q \circ 2 = 0$ が $0$ であること、および $2k$ が各整数 $k$ に対して偶数であることを確認し、したがって $2k = 1$ には解がありません。
:::

::: proposition prop:abc-free-not-abelian (自由アーベル群はアーベル圏を形成しません)
有限ランクの自由アーベル群の $\mathsf{Ab}$ の完全なサブカテゴリ $\mathcal{F}$ は加法的であり、カーネルとコーカーネルを持ちますが、アーベルではありません。
:::

::: proof
カテゴリ $\mathcal{F}$ には $0$ が含まれており、直接和で閉じられているため、加算的です。 $f \colon \mathbb{Z}^k \to \mathbb{Z}^n$にしましょう。 $\mathsf{Ab}$ のカーネルは $\mathbb{Z}^k$ のサブグループであるため、有限ランク (@thm:snf-submodule-free) はありません。これは $\mathcal{F}$ にあるため、$\mathcal{F}$ のカーネルになります。コーカーネルの場合、$S$ を、整数 $a \ne 0$ に対する $y \in \mathbb{Z}^n$ と $a y \in \operatorname{im} f$ のセットとします。次に、$S$ はサブグループで、$\mathbb{Z}^n / S$ はねじれがないため、フリー (@cor:snf-torsion-free) になります。 $h \colon \mathbb{Z}^n \to F$ と $F$ を無料にして、$h f = 0$ にします。 $y \in S$ と $a y \in \operatorname{im} f$ の場合、$a h(y) = 0$ が得られるため、$F$ としての $h(y) = 0$ にはねじれがありません。したがって、$h$ は $S$ で消滅し、$\mathbb{Z}^n \to \mathbb{Z}^n / S$ を介してまったく 1 つの方法で因数分解されます。したがって、このマップは $\mathcal{F}$ の $f$ のコアカーネルです。

では、$f = 2 \colon \mathbb{Z} \to \mathbb{Z}$ にしてみましょう。そのカーネルは $0$ であるため、$f$ は @prop:abc-mono-kernel によってモノラルになります。ここでは $S = \mathbb{Z}$ なので、$\mathcal{F}$ のコアカーネルは $\mathbb{Z} \to 0$ であり、$f$ はデュアル ステートメントによるエピです。ただし、$1 \notin 2 \mathbb{Z}$ であるため、$f$ は同型写像ではありません。 @def:abc-abelian の後の発言から、$\mathcal{F}$ はアーベル系ではありません。
:::

::: lean prop:abc-free-not-abelian
:::

@thm:abc-coimage-image の言語では、マップ $2$ は共像 $\mathbb{Z} / 0 = \mathbb{Z}$ とイメージ $\ker(\mathbb{Z} \to 0) = \mathbb{Z}$ を持ち、$\bar f = 2$ は同型ではありません。さらに 2 つのカテゴリが別の方法で失敗します。

1. *トポロジカル アーベル群。* これらは、カーネルとコーカーネルとの加法的なカテゴリを形成します。 $\mathbb{R}$ のアイデンティティは、離散トポロジーから通常のトポロジーまで、連続、モノ、エピです。そのコイメージは離散トポロジーの $\mathbb{R}$ であり、そのイメージは通常のトポロジーの $\mathbb{R}$ であり、$\bar f$ は同相写像ではありません。
2. *グループとポイント セット。* $\mathsf{Grp}$ と $\mathsf{Set}_\ast$ にはゼロ オブジェクト、カーネル、コーカーネルがありますが、それらは加算的ではありません。 $\mathsf{Grp}$ では、正規ではないサブグループは単型性であり、カーネルではありません。

## 関手のカテゴリ

::: proposition prop:abc-functor-category (ファンクターカテゴリーはアーベル関数です)
$\mathcal{C}$ を小圏、$\mathcal{A}$ をアーベル圏とする。したがって、[[functor-category|functor category]] $[\mathcal{C}, \mathcal{A}]$ はアーベル関数です。その和、ゼロ オブジェクト、双積、カーネル、およびコーカーネルは、$\mathcal{C}$ の各オブジェクト $X$ で計算され、自然変換 $\alpha$ は、各 $\alpha_X$ が正確にモノ、エピ、または同型です。
:::

::: proof
自然変換 $\alpha, \beta \colon F \Rightarrow G$ の場合、双線形性による $G(g) \circ (\alpha_X + \beta_X) = (\alpha_{X'} + \beta_{X'}) \circ F(g)$ なので、ファミリー $(\alpha_X + \beta_X)_X$ は自然です。したがって、$[\mathcal{C}, \mathcal{A}]$ は前加算的です。バイプロダクト、カーネル、コーカーネルは有限極限と極限であり、@thm:lim-pointwise とその双対により、これらは $[\mathcal{C}, \mathcal{A}]$ に存在し、各 $X$ で計算されます。定数関手 $0$ はゼロ オブジェクトです。変換 $\alpha$ は、そのカーネルが $0$ (@prop:abc-mono-kernel) である場合、つまり、各 $\ker \alpha_X$ が $0$ である場合、つまり、各 $\alpha_X$ がモノラルである場合に、正確にモノラルになります。 $\alpha$ がモノラルの場合、各 $\alpha_X$ はそのコーカーネルのカーネルであるため、両方が各 $X$ で計算されるため、$\alpha$ はそのコーカーネルのカーネルになります。準同型の場合は二重。各 $\alpha_X$ の同型による変換は、逆 $(\alpha_X^{-1})_X$ による同型です。
:::

::: lean prop:abc-functor-category
:::

3 つの例が続きます。

1. *表現。* グループ $G$ とフィールド $K$ の場合、関手 $\mathsf{B}G \to \mathsf{Vect}_K$ はベクトル空間上の $G$ の表現であり、アーベル圏を形成します。表現のマップのカーネルは、$G$ のアクションが制限された線形マップのカーネルです。
2. *マップのチェーン。* ポセット $\{0 < 1 < 2\}$ の場合、$\mathsf{Ab}$ への関手はアーベル群のダイアグラム $A_0 \to A_1 \to A_2$ です。射は 3 つのマップの可換梯子であり、そのカーネルは 3 つのカーネルの図です。
3. *プレシーブ。* 空間 $T$ の場合、$T$ 上のアーベル群の [[presheaf|presheaves]] は、開集合のポセットの反対から $\mathsf{Ab}$ への関手であり、アーベル圏を形成します。第 12 章では、層もアーベル圏を形成しますが、そのコーカーネルは各開集合で計算されないことを示しています。

::: check chk:abc-abelian
1. $f \colon \mathbb{Z}/12 \to \mathbb{Z}/8$、$f(x) = 2x$ の場合、剰余類のマップとして $\bar f$ を記述します。
2. $\mathsf{Ab}$ において、包含 $\mathbb{Z} \to \mathbb{Q}$ は準同型ですか?そのコイメージ、そのイメージ、そしてその核を見つけてください。
3. 有限階数の自由アーベル群の範疇で、$\left(\begin{smallmatrix} 2 \\ 4 \end{smallmatrix}\right) \colon \mathbb{Z} \to \mathbb{Z}^2$ のコーカーネルを見つけます。
:::
