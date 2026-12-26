---
title: 単型性と準型性
---

関数は、異なるポイントを異なるポイントに送信する場合、単射的になります。この定義ではポイントが使用されるため、カテゴリのオブジェクトにはポイントが必要ありません。このセクションでは、「単射法」と「全射法」を矢印のみを使用するキャンセル則に置き換えます。 $\mathsf{Set}$ では、新しい概念が古い概念と一致します。他のカテゴリでは異なる場合があり、その違いは各カテゴリが何を認識しているかを示しています。

## キャンセル

::: definition def:cat-mono-epi (単型性と準型性)
$\mathcal{C}$ をカテゴリとします。

1. すべてのオブジェクト $W$ およびすべての $g, h \colon W \to X$ について、$m \circ g = m \circ h$ が $g = h$ を意味する場合、射 $m \colon X \to Y$ は **単射** です。
2. 射 $e \colon X \to Y$ は、すべてのオブジェクト $Z$ およびすべての $g, h \colon Y \to Z$ について、$g \circ e = h \circ e$ が $g = h$ を意味する場合、**準同射** です。
:::

::: lean def:cat-mono-epi
:::

$m$ は *mono* または *monic*、$e$ は *epi* または *epic* とも言います。単型性は左側でキャンセルされ、準同型は右側でキャンセルされます (@fig:cat-mono-epi)。

::: figure fig:cat-mono-epi {fig=f6-cat-mono-epi width=0.9}
2つのキャンセル法。左: $m$ は、$m \circ g = m \circ h$ が $g = h$ を強制法する場合の単型性です。右: $e$ は、$g \circ e = h \circ e$ が $g = h$ を強制法するときの準同型です。プログラムは、2 要素と 3 要素のセット間のすべてのマップで両方の法則をチェックし、単射的でないマップはキャンセルできないことを示します。
:::

すべての同型写像は両方です。$m \circ g = m \circ h$ の場合は、左側の $m^{-1}$ と合成します。この章の最後にある Lean の演習では、これを Mathlib で証明します。 $(m' \circ m) \circ g = (m' \circ m) \circ h$ は $m \circ g = m \circ h$ を与え、次に $g = h$ を与えるため、単型性の複合は単型性です。 $m' \circ m$ が単型性の場合、$m$ も単型性です。

有限カテゴリでは、定義は有限テストであり、`fincat` がそれを実行します。

::: algorithm alg:cat-mono-epi (射は単写ですか?)
1. 同じソースとターゲットが $m$ のソースを持つ射のペア $g \neq h$ ごとに
2. | $m \circ g = m \circ h$の場合、「単型ではない」を返す
3. 「単型性」を返す
:::

::: lean alg:cat-mono-epi
:::

```go file=examples/F6/fincat/fincat.go region=mono
for g := range c.Src {
    for h := range c.Src {
        if g != h && c.Tgt[g] == c.Src[m] && c.Tgt[h] == c.Src[m] && c.Src[g] == c.Src[h] &&
            c.Comp[m][g] == c.Comp[m][h] {
            return false
        }
    }
}
```

準同型のテストは、反対側の複合材料についても同じです。薄いカテゴリでは、与えられた端を持つ $g$ が最大 1 つしか存在しないため、すべての射はモノラルとエピの両方になります。 @ex:cat-finite の並列ペアでは、射 $u$ はモノおよびエピであり、逆変換はありません。 $a^2 = 0$ を持つモノイド $\{1, a, 0\}$ では、$a \circ a = a \circ 0$ と $a \circ a = 0 \circ a$ なので、要素 $a$ はどちらでもありません。テスト `TestMonoEpiInAMonoid` はこれを確認します。

## 構造を持つ集合のカテゴリ内

集合 $X$ の点は、一点集合から $X$ へのマップです。他のカテゴリでは、いくつかのオブジェクトが同じ役割を果たし、単型性は単射的になります。

::: theorem thm:cat-mono-concrete (単型写像は単射写像です)
$\mathsf{Set}$、$\mathsf{Grp}$、$\mathsf{Ab}$、$\mathsf{Ring}$、$\mathsf{Vect}_K$、$\mathsf{Mod}_R$、および $\mathsf{Top}$ では、射は単射射である場合にのみ単射となります。
:::

::: proof
$m \colon X \to Y$ を単射法とし、$m \circ g = m \circ h$ とします。次に、各 $w$ の $m(g(w)) = m(h(w))$、つまり $g(w) = h(w)$、および $g = h$ がマップとして表示されます。これらのカテゴリのそれぞれでは、射はそのマップによって固定されるため、射としては $g = h$ になります。

逆に、$m$ を単型とし、$x \neq x'$ を $X$ とします。テスト オブジェクト $T$ と、$x$ と $x'$ を抽出する射 $g, h \colon T \to X$ を選択します。

1. $\mathsf{Set}$ および $\mathsf{Top}$ では、$T$ は 1 点セットまたは空間で、$g$、$h$ は値 $x$、$x'$ を持つ定数マップです。
2. $\mathsf{Grp}$ および $\mathsf{Ab}$、$T = \mathbb{Z}$ では、$g(n) = x^n$ および $h(n) = x'^n$ では、加法表記で $nx$ および $nx'$ と書きます。
3. $\mathsf{Ring}$、$T = \mathbb{Z}[t]$、$g$、$h$ では、$x$ と $x'$ での評価 (A4、@prop:pring-universal。$\mathbb{Z}$ のイメージはすべての要素と可換であるため、ターゲットが可換でない場合でも証明は機能します)。
4. $\mathsf{Vect}_K$ および $\mathsf{Mod}_R$ では、$T$ は $K$ または $R$、$g(\lambda) = \lambda x$ および $h(\lambda) = \lambda x'$ です。

次に、$g \neq h$、つまり $m \circ g \neq m \circ h$ です。これら 2 つのマップは、$T$ のジェネレーターを $m(x)$ と $m(x')$ に送信し、その値によって決定されます。つまり$m(x) \neq m(x')$。
:::

::: lean thm:cat-mono-concrete
:::

準同型についてはそのような統一的な証明はなく、答えは異なります。 $\mathsf{Set}$ では、エピ同型は全射法です。$e \colon X \to Y$ が $y$ を欠落した場合、他の場所の $y$ および $0$ での $1$ であるマップ $g \colon Y \to \{0, 1\}$、および定数マップ $h = 0$ は、$g \circ e = h \circ e$ を満たしますが、$g \neq h$ を満たします。同じ考え方が、商マップ $Y \to Y / e(X)$ とゼロ マップを使用する $\mathsf{Vect}_K$ と、$Y \to Y/e(X)$ を使用する $\mathsf{Ab}$ でも機能します。 $\mathsf{Top}$ では、不連続空間へのすべてのマップが連続しているため、不連続トポロジが与えられたターゲット $\{0, 1\}$ で動作します。 $\mathsf{Ring}$では失敗します。

::: theorem thm:cat-epi-ring (Q に Z が含まれるのは準同型です)
$\mathsf{Ring}$ では、包含 $i \colon \mathbb{Z} \to \mathbb{Q}$ は単型写像および準同型写像であり、同型写像ではありません。
:::

::: proof
単射なので、@thm:cat-mono-concreteによる単型性です。これは全射ではないため、逆関数はなく、同型写像でもありません。

$f, g \colon \mathbb{Q} \to R$ が $f \circ i = g \circ i$ との環準同型であるとすると、$f$ と $g$ は $\mathbb{Z}$ に一致します。 $n \neq 0$ を整数とします。次に、$n$ と $1/n$ は $\mathbb{Q}$ で通勤するため、同様に $f(n) f(1/n) = f(n \cdot 1/n) = f(1) = 1$、$f(1/n) f(n) = 1$ となります。したがって、$f(n)$ は、$R$ が可換でない場合でも、逆 $f(1/n)$ を使用した $R$ で可逆です。 $g$、$f(n) = g(n)$も同様です。要素には逆数が 1 つあるため、$f(1/n) = g(1/n)$ になります。それから
$$ f(m/n) = f(m) f(n)^{-1} = g(m) g(n)^{-1} = g(m/n) $$
すべての $m$ および $n \neq 0$。つまり、$f = g$。 @fig:cat-z-to-q は、この議論の半分を描画します。
:::

::: lean thm:cat-epi-ring
:::

::: figure fig:cat-z-to-q {fig=f6-cat-z-to-q width=0.9}
$\mathbb{Z} \to \mathbb{Q}$ がリングの準同型である理由。左: $i$ を含めた後、$\mathbb{Q}$ の $f$ と $g$ が一致します。右: $3/4$ の値は、$3$ および $4$ の値によって $f(3/4) = f(3) f(4)^{-1}$ として固定されます。プログラムは、小さな分数での $q \mapsto (q, q)$ から $\mathbb{Q} \times \mathbb{Q}$ への準同型についてこの式をチェックします。
:::

同じ証明は、ドメイン $R$ の分数 $S^{-1}R$ の各リングが $R$ (A4、@def:idom-ring-of-fractions) からエピモーフィズムを受けることを示しています。トポロジでは、高密度サブセットが $\mathbb{Q}$ の $\mathbb{Z}$ の役割を果たします。ハウスドルフ空間と連続写像のカテゴリには $\mathsf{Haus}$ と書きます。

::: proposition prop:cat-epi-hausdorff (高密度の画像が準同型性を与える)
$\mathsf{Haus}$ では、$Y$ で画像が密な連続写像 $e \colon X \to Y$ が準同型です。したがって、包含 $\mathbb{Q} \to \mathbb{R}$ は $\mathsf{Haus}$ の準同型であり、全射ではありません。
:::

::: proof
$g, h \colon Y \to Z$ を $Z$ ハウスドルフおよび $g \circ e = h \circ e$ とします。 $E = \{y : g(y) = h(y)\}$にしましょう。 $y \notin E$ の場合、$g(y) \neq h(y)$ には互いに素な開いた近傍 $U$ と $V$ があります。セット $W = g^{-1}(U) \cap h^{-1}(V)$ は開いており、$y$ が含まれていますが、$E$ がありません。したがって、$E$は閉じられています。 $e(X)$ が含まれており、密度が高いため、$E = Y$ と $g = h$ になります。
:::

::: lean prop:cat-epi-hausdorff
:::

$\mathsf{Top}$ では、上記の非離散空間 $\{0, 1\}$ により、同じ包含 $\mathbb{Q} \to \mathbb{R}$ は準同型ではありません。射がエピであるかどうかはカテゴリによって異なります。カテゴリが小さいほどテスト矢印 $g$、$h$ が少なくなるため、キャンセルが簡単になります。

グループの場合、答えは再び「全射的」ですが、サブグループが正規である必要はなく、$H/K$ がグループである必要もないため、証明には新しいアイデアが必要です。

::: theorem thm:cat-epi-grp (群の準同型性は全射的である)
$\mathsf{Grp}$ では、射は全射である場合、まさに準射となります。
:::

::: proof
全射準同型は、$\mathsf{Set}$ のように、右側でキャンセルされます。逆に、$f \colon G \to H$ を準同型写像とし、そのイメージ $K = f(G)$ が $H$ のすべてではないものとします。 $H$ から、$K$ には一致するが、異なる [@linderholm1970] である 2 つの準同型 $g_1, g_2$ を構築します。

$X$ を、$H$ 内の $K$ の左剰余類 $yK$ と 1 つの新しい点 $\infty$ のセットとします。 $\operatorname{Sym}(X)$ を $X$ の全単射のグループとする。 $g_1(h)(yK) = hyK$ と $g_1(h)(\infty) = \infty$ で $g_1 \colon H \to \operatorname{Sym}(X)$ を定義します。これは $H$ の剰余類に対する作用であるため、$g_1$ は準同型です。 $\sigma \in \operatorname{Sym}(X)$ で剰余類 $K$ と点 $\infty$ を交換し、他の点を固定します。 $g_2(h) = \sigma \, g_1(h) \, \sigma^{-1}$にしましょう。準同型の共役は準同型です。

$k \in K$ の場合、全単射 $g_1(k)$ は $K$ と $\infty$ を修正し、他の剰余類を相互にマッピングします。したがって、$\sigma$ および $g_2(k) = g_1(k)$ と通信します。したがって、$g_1 \circ f = g_2 \circ f$。

$h \in H$ を $h \notin K$ と組み合わせます。次に、$hK \neq K$、つまり $\sigma$ は $hK$ を修正し、
$$ g_2(h)(\infty) = \sigma(g_1(h)(K)) = \sigma(hK) = hK \neq \infty = g_1(h)(\infty) . $$
したがって、$g_1 \neq g_2$ および $f$ は準同型ではありません。
:::

::: lean thm:cat-epi-grp
:::

## 分割単型性と分割準同型

左逆関数を持つ関数は単射関数であり、右逆関数を持つ関数は全射関数です。これらの事実の矢印の形は、モノやエピよりも強力です。

::: definition def:cat-split (分割単型性と分割準同型性)
射 $m \colon X \to Y$ は、$r \colon Y \to X$ と $r \circ m = 1_X$ がある場合、**分割単射** です。すると、$r$ は $m$ の *撤回* になります。射 $e \colon X \to Y$ は、$e \circ s = 1_Y$ を持つ $s \colon Y \to X$ がある場合の **分割準同射 ** です。したがって、$s$ は $e$ の *セクション* です。
:::

::: lean def:cat-split
:::

分割単型性は単型性です。$m \circ g = m \circ h$ から $r$ と合成して $g = h$ を取得します。同様に、分割されたエピモーフィズムはエピモーフィズムです。定義では、$r$ はセクション $m$ を持つ分割エピモフィズムです。 `fincat` の関数 `Retraction` および `Section` は、$r$ または $s$ のホムセットバックを検索します。

::: example ex:cat-split (分割と分割失敗)
1. $\mathsf{Vect}_K$ では、すべての単型性とすべての準型性が分割されます。単射線形写像 $m \colon V \to W$ には後退があります。$m(V)$ の基底を $W$ の基底に拡張し、新しい基底ベクトルを $0$ に送信します。
2. $\mathsf{Ab}$ では、マップ $\mathbb{Z} \to \mathbb{Z}$、$n \mapsto 2n$ は分割されない単型です。 $r$ を撤回すると $1 = r(2) = 2r(1)$ が得られますが、$1$ は均等ではありません。
3. $\mathsf{Ab}$ では、商 $\mathbb{Z} \to \mathbb{Z}/2$ は分割されない準同型です。セクションは準同型 $\mathbb{Z}/2 \to \mathbb{Z}$ となり、唯一のセクションは $0$ です。
4. $\mathsf{Top}$ では、閉じた円板 $D^2$ に円 $S^1$ が含まれることは単写性です。分割されません。リトラクション $D^2 \to S^1$ は存在しません。これは Brouwer 不動点定理の背後にある定理であり、その証明には代数トポロジーが必要です。
:::

$\mathsf{Set}$ では、分割は選択に関するステートメントです。

::: proposition prop:cat-split-choice (セット内の分割)
$\mathsf{Set}$ では、空ではないソースを持つすべての単射関数は分割単相性です。 「すべての全射関数は分割エピ同型である」というステートメントは選択公理と同等です。
:::

::: proof
$m \colon X \to Y$ を単射法とし、$x_0 \in X$ を修正します。 $y$ が画像内にある場合は、$r(y)$ を $m(x) = y$ を持つ一意の $x$ として定義し、それ以外の場合は $x_0$ として定義します。続いて$r \circ m = 1_X$。

選択した公理 (F3、@def:zfc-choice) を仮定し、$e \colon X \to Y$ を全射的とします。ファイバー $e^{-1}(y)$ は空でないセットのセットを形成します。選択関数は、$s(y) \in e^{-1}(y)$ を選択し、次に $e \circ s = 1_Y$ を選択します。逆に、$\mathcal{F}$ を空でないセットのセットとする。 $X = \{(A, a) : A \in \mathcal{F}, a \in A\}$ と $e(A, a) = A$ にしましょう。すると、$e \colon X \to \mathcal{F}$ は全射法になります。セクション $s$ には $s(A) = (A, a)$ と $a \in A$ があり、$A \mapsto a$ は選択機能です。
:::

::: lean prop:cat-split-choice
:::

空集合は単型性の例外です。マップ $\varnothing \to \{0\}$ は単射ですが、マップ $\{0\} \to \varnothing$ はありません。

## モノラルとスプリットエピを一緒に

@thm:cat-epi-ring は、モノとエピが同型ではないことを示しています。 1回の分割で十分です。

::: theorem thm:cat-split-iso (モノである分割エピ同型は同型である)
$f \colon X \to Y$ を単写像および分割エピモルフィズムとする。したがって、$f$ は同型写像です。同様に、分割された単型であるエピ同型は同型です。
:::

::: proof
$s$ をセクションとするので、$f \circ s = 1_Y$ となります。それから
$$ f \circ (s \circ f) = (f \circ s) \circ f = f = f \circ 1_X . $$
$f$ は単型なので、$s \circ f = 1_X$。したがって、$s$ は $f$ の逆になります。 2 番目のステートメントには、すべての合成を逆にした同じ証明があります。
:::

::: lean thm:cat-split-iso
:::

証明の最後の文は、@sec:cat-constructions の主題である双対性の最初のケースです。

::: pitfall pit:cat-epi-not-surjective (エピはオンという意味ではありません)
「準同型」と「全射」は、$\mathsf{Set}$、$\mathsf{Grp}$、$\mathsf{Ab}$、$\mathsf{Vect}_K$、$\mathsf{Top}$では一致し、$\mathsf{Ring}$、$\mathsf{Haus}$では異なります。エピ同型がオンであると仮定しないでください。また、モノとエピである射が逆を持つと仮定しないでください。カテゴリを確認してください。
:::

::: check chk:cat-mono-epi
1. $12$ の約数の範疇では、射 $2 \to 4$ は単型ですか?準同型？スプリット？
2. 包含 $\mathbb{Z} \to \mathbb{Z}[\tfrac12]$ は $\mathsf{Ring}$ の準同型ですか?
3. $\mathsf{Set}$ では、分割されない単相性を与えます。
:::
