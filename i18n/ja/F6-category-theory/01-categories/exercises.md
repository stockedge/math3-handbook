---
title: 演習
---

::: exercise exr:cat-divisors-of-6 {level=1}
割り算の順序で $P = \{1, 2, 3, 6\}$ とします。 $P$ の圏の射をリストし、恒等式ではないペアの構成表を書きます。図面内のどの正方形が往復するのでしょうか?また、なぜそうしなければならないのでしょうか?
:::

::: exercise exr:cat-n-plus-isos {level=1}
$\mathsf{B}(\mathbb{N}, +)$、$\mathsf{B}(\mathbb{Z}, +)$、および $\mathsf{B}(\mathbb{Z}, \cdot)$ の同型を見つけます。グループイドは 3 つのカテゴリのうちどれですか?
:::

::: exercise exr:cat-two-objects {level=1}
2 つのオブジェクト $a$ および $b$ を使用し、$a$ から $b$ または $b$ から $a$ への射を含まないすべてのカテゴリを記述します。そのうちのどれがグループイドですか?射が正確に 2 つあるのはどれですか?
:::

::: exercise exr:cat-opposite-poset {level=1}
$(P, \le)$ をポセットとします。 $P$ のカテゴリの反対は、$P$ 上の逆順の $\ge$ のカテゴリであることを示します。 $\mathsf{2}$の反対は何ですか?
:::

::: exercise exr:cat-one-sided-identity {level=1}
$X$ をカテゴリのオブジェクトとし、ターゲット $X$ を持つすべての射 $f$ に対して $e \colon X \to X$ が $e \circ f = f$ を満たすようにします。 $e = 1_X$ を表示します。 $e$ の 2 つのアイデンティティ法のうち 1 つだけが必要です。
:::

::: exercise exr:cat-left-right-inverse {level=1}
$f \colon X \to Y$ とし、$g, h \colon Y \to X$ が $g \circ f = 1_X$ および $f \circ h = 1_Y$ を満たすようにします。 $g = h$ を示し、$f$ が同型であることを推測します。
:::

::: exercise exr:cat-mono-ring {level=2}
環準同型が単射である場合、正確に $\mathsf{Ring}$ の単型性であることを示します。リング $\mathbb{Z}[t]$ の役割を書き出し、証明で $\mathbb{Z}[t]$ のどのプロパティが使用されるかを言います。
:::

::: exercise exr:cat-epi-set {level=2}
関数が全射的である場合に、関数が $\mathsf{Set}$ の準同型であることを示します。次に、同じことが $\mathsf{FinSet}$ にも当てはまることを示し、なぜそこでも証明が機能するのかを述べます。
:::

::: exercise exr:cat-gaussian {level=2}
全射環準同型が $\mathsf{Ring}$ の準同型であることを示します。次に、包含 $\mathbb{Z} \to \mathbb{Z}[i]$ が $\mathsf{Ring}$ の準同型ではないことを示し、@thm:cat-epi-ring と比較します。
:::

::: exercise exr:cat-split-ab {level=2}
1. $\mathsf{Vect}_K$ のすべての準同型が分割されていることを示します。
2. 包含 $\mathbb{Z} \to \mathbb{Q}$ が分割されていない $\mathsf{Ab}$ の単型であることを示します。
3. 分割されていない $\mathsf{Ab}$ の準同型を見つけます。
:::

::: exercise exr:cat-fields-initial {level=2}
カテゴリのオブジェクト $I$ は、$I$ から各オブジェクトに対して射が 1 つだけ存在する場合、*初期* になります。 $\mathbb{Z}$ が $\mathsf{Ring}$ の初期値であることを示します。次に、体と環準同型写像の圏には初期目的語がないことを示します。 (ヒント: フィールドの準同型は特性を尊重します。) 特性 $p$ のフィールドのカテゴリの初期オブジェクトを見つけます。
:::

::: exercise exr:cat-monoids-three {level=2 compute=true}
同型までの 3 つの要素を持つすべてのモノイド、つまり 1 つのオブジェクトと 3 つの射を持つ圏を手動で見つけます。要素 $1$、$a$、および $b$ を使用し、反転可能な要素のサブグループによってケースを並べ替えます。作成したリストと `fincat.Monoids(3)` が検出した $7$ モノイドを比較します。次に、`fincat.Monoids(4)` を実行し、$4$ 次のモノイドをカウントします。
:::

::: exercise exr:cat-lean-iso-mono {level=2 lean=true}
Mathlib では、`g : Z ⟶ X` と `f : X ⟶ Y` の合成は `g ≫ f`、最初に `g`、次に `f` と書かれます。同型写像がキャンセルできることを証明する：

```lean
import Mathlib.CategoryTheory.Iso
open CategoryTheory

example {C : Type*} [Category C] {X Y Z : C} (f : X ⟶ Y) [IsIso f] (g h : Z ⟶ X)
    (w : g ≫ f = h ≫ f) : g = h := by
  sorry
```

この記述は、本書の表記 $g \circ f$ では、@def:cat-mono-epi の 2 つのキャンセル法則のうちどちらを表しますか?
:::

::: lean exr:cat-lean-iso-mono
:::

::: exercise exr:cat-mono-divisible {level=3}
1. $\mathsf{Grp}$ と $\mathsf{Top}$ の @thm:cat-mono-concrete の証明を完全に書き出します。
2. アーベル群 $D$ は、各 $d \in D$ と各整数 $n \ge 1$ に対して、$nx = d$ を持つ $x \in D$ が存在する場合に *割り切れます*。 $\mathbb{Q}$ と $\mathbb{Q}/\mathbb{Z}$ が割り切れること、および準同型写像のもとで割り切れる群の像が割り切れることを示します。
3. 分割可能な群の $\mathsf{Ab}$ の完全なサブ圏で、商マップ $\mathbb{Q} \to \mathbb{Q}/\mathbb{Z}$ が単型であることを示します。したがって、単型性は単射的である必要はなく、パート 1 はこのカテゴリでは失敗します。
:::

::: exercise exr:cat-epi-dense {level=3}
@prop:cat-epi-hausdorff の逆を証明します。$\mathsf{Haus}$ の準同型 $e \colon X \to Y$ は密なイメージを持ちます。 (ヒント: $C$ を $e(X)$ の閉包とします。$Y$ の 2 つのコピーを $C$ に沿って接着し、結果の $Z$ がハウスドルフであることを示し、2 つの包含 $Y \to Z$ を比較します。)
:::

::: exercise exr:cat-localization {level=3}
$R$ を整数領域、$S$ を $0 \notin S$ (A4、@def:idom-ring-of-fractions) との乗法集合とします。写像 $R \to S^{-1}R$、$a \mapsto a/1$ が $\mathsf{CRing}$ の単型写像および準写像であることを示します。いつ同型写像になるのでしょうか？
:::

::: exercise exr:cat-slice-iso {level=3}
$X$をセットとします。

1. $f$ が全単射の場合、$p \colon A \to X$ から $q \colon B \to X$ への $\mathsf{Set}/X$ の射 $f$ は、まさに $\mathsf{Set}/X$ の同型射であることを示します。
2. ファイバー $p^{-1}(x)$ と $q^{-1}(x)$ が各 $x \in X$ に対して同じ濃度を持つ場合、$p$ と $q$ は $\mathsf{Set}/X$ の同型オブジェクトであると推定します。
3. $\mathsf{Set}/\{0, 1\}$ の完全なサブカテゴリには、最大 $3$ 要素を含むセットからのマップであるオブジェクトの同型オブジェクトのクラスがいくつありますか?
:::

::: exercise exr:cat-linderholm {level=4 source=linderholm1970}
この演習は @thm:cat-epi-grp を通じて機能します。

1. $H = S_3$ と $K = A_3$ とします。証明の集合 $X$ を列挙し、$h = (1\,2)$ に対する $X$ の順列として $g_1(h)$ と $g_2(h)$ を書きます。 $g_1$ と $g_2$ が $A_3$ で一致していることを確認します。
2. $\mathsf{Ab}$ でのエピモーフィズムが全射であることをより短い証明によって示します。商マップ $H \to H/K$ をゼロ マップと比較します。この証明が $\mathsf{Grp}$ で失敗するのはなぜですか?
3. @thm:cat-epi-grp の証明が有限群の完全なサブ圏でも機能することを示します。
:::

::: exercise exr:cat-freyd-outline {level=4 source=freyd1970}
$\mathsf{hTop}_*$ を、そのオブジェクトが尖った空間であり、その射がホモトピー (G1、@def:fsp-homotopy) に基づく尖った写像のクラスである圏とします。各オブジェクトをセットに送信し、各射を関数に送信する方法がある場合は、カテゴリ *concrete* を呼び出します。この代入では、合成と恒等性を尊重する必要があり、同じ目的を持つ異なる射を異なる関数に送信する必要があります。第 2 章ではこれを正確に説明します。 Freyd は、$\mathsf{hTop}_*$ が具体的な [@freyd1970] ではないことを証明しました。

1. $\mathsf{Set}$、$\mathsf{Grp}$、および @ex:cat-concrete のすべてのカテゴリが具体的である理由を説明してください。
2. ターゲット $X$ を持つすべての射のセットに $X$ を送信することで、すべての小カテゴリが具象であることを示します。
3. Freyd の論文の概要を読んでください。具体的な圏が持ち、$\mathsf{hTop}_*$ に欠けている射の性質を述べます。
:::

## それについて話してください

- $\mathsf{B}(\mathbb{Z}/3)$ では、グループの要素は矢印になり、オブジェクトには情報がありません。 $\mathsf{B}(\mathbb{Z}/3)$ とグループ $\mathbb{Z}/3$ が同じものであるかどうか、また何が答えとしてカウントされるかを友人と話し合ってください。
- 包含物 $\mathbb{Z} \to \mathbb{Q}$ はリングの準同型です。 「エピモーフィズム」というのはこれに対して悪い名前なのでしょうか、それともこの例は指輪について何か真実を述べているのでしょうか?議論では式 $f(m/n) = f(m) f(n)^{-1}$ を使用してください。
- 双対性は、1 つの定理を支払うことで 2 つの定理を証明します。 A3 または G1 から双対が真である定理と双対が偽である定理を見つけて、その違いを説明してください。
- $12$ の約数の圏を、割り算は知っているが圏は知らない人に教えます。 @fig:cat-divisors を見せる前に、ハッセ図を描かせ、含まれるすべての矢印、恒等式、合成を数えるよう依頼します。
- 小規模プロジェクト: パッケージ `fincat` を使用して、$n \le 200$ ごとに $n$ の約数のカテゴリを構築し、その射の数を $\sum_{e \mid n} d(e)$ と比較します ($d(e)$ は $e$ の約数の数です)。次に、$n$ の素因数分解の指数の観点から、この数値の式を見つけます。
