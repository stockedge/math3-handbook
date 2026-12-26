---
title: 演習
---

::: exercise exr:fnt-forget-faithful {level=1}
忘却関手 $U \colon \mathsf{Grp} \to \mathsf{Set}$ が忠実であり、完全ではないことを示します。それはオブジェクトに対して単射的ですか? つまり、2 つの異なるグループが同じ基底セットを持つことができますか?
:::

::: exercise exr:fnt-monotone {level=1}
$P$ と $Q$ をポーズセットとし、カテゴリとして見ます。関手 $P \to Q$ が単調写像 $P \to Q$ と同じであることを示します。どの単調マップが完全関手ですか?
:::

::: exercise exr:fnt-mod-two {level=1}
アーベル群 $A$ の場合は、$2A = \{2a : a \in A\}$ とします。 $A \mapsto A/2A$ が関手 $\mathsf{Ab} \to \mathsf{Ab}$ であることを示します。それが準同型に対して何を行うかを述べ、法則を確認してください。 $\mathbb{Z}$、$\mathbb{Z}/6$、$\mathbb{Z}/2 \times \mathbb{Z}/4$ にはどのような影響がありますか?
:::

::: exercise exr:fnt-identity-constant {level=1}
$\mathcal{C}$ と $\mathcal{D}$ をカテゴリとし、$D$ を $\mathcal{D}$ のオブジェクトとします。恒等関手 $1_{\mathcal{C}}$ と値 $D$ の定数関手について、関手の法則を確認します。定数関手はどのような場合に忠実になるのでしょうか?
:::

::: exercise exr:fnt-split-mono {level=2}
$F \colon \mathcal{C} \to \mathcal{D}$ を関数とし、$m$ を $\mathcal{C}$ (@def:cat-split) の分割単型性とします。 $F(m)$ が分割単型であることを示します。次に、完全で忠実な関手は同型を反映することを示します。$F(f)$ が同型である場合、$f$ も同型です。
:::

::: exercise exr:fnt-pi0 {level=2}
$\pi_0 \colon \mathsf{Top} \to \mathsf{Set}$ が関手であることを詳細に示します。$\pi_0(f)$ が適切に定義されていることを確認し、2 つの法則を確認します。次に、$\pi_0$ を使用して、線 $L$ の $\mathbb{R}^2$ と $\mathbb{R}^2 \setminus L$ が同相ではないことを示します。
:::

::: exercise exr:fnt-discrete {level=2}
$\mathcal{I}$ を離散圏とし、$F, G \colon \mathcal{I} \to \mathcal{D}$ を 2 つの関手とします。射影 $\alpha_i \colon F(i) \to G(i)$ のすべての族が自然な変換であることを示します。次に、$\mathcal{I}$ に 2 つのオブジェクトと $\mathcal{D} = \mathsf{Set}$ を持たせ、$F$ が値 $\{0, 1\}$、$\{0\}$、および $G$、値 $\{0, 1, 2\}$、$\{0, 1\}$ を取るときの、$F$ から $G$ への自然な変換を数えます。
:::

::: exercise exr:fnt-singleton {level=2}
シングルトン マップ $\eta_X \colon X \to \mathcal{P}(X)$ が $1_{\mathsf{Set}}$ から共変べき乗集合関手へ自然であることを示します。次に、$\mathcal{P}$ から $1_{\mathsf{Set}}$ への反対方向への自然な変換がないことを示します。 (空集合を見てください。)
:::

::: exercise exr:fnt-ab-full {level=2}
$\mathsf{Ab} \to \mathsf{Grp}$ が完全かつ忠実であることを示します。 Is the forgetful functor $\mathsf{CRing} \to \mathsf{Ring}$ full? Is the forgetful functor $\mathsf{Ring} \to \mathsf{Ab}$ full?
:::

::: exercise exr:fnt-count-nats {level=2 compute=true}
$F \colon \mathsf{2} \to \mathsf{FinSet}$ が $0$ を $\{0, 1, 2\}$ に、$1$ を $\{0, 1\}$ に、矢印 $0 \to 1$ を $u(0) = u(1) = 0$ と $u(2) = 1$ を持つマップ $u$ に送信します。 $G$ が $0$ と $1$ を $\{0, 1\}$ に送信し、矢印をアイデンティティ マップに送信します。

1. $F$ から $G$ への自然な変換をリストします。自然な変換は、マップ $a_0$、$a_1$ と $G(u) \circ a_0 = a_1 \circ u$ のペアです。
2. $a_1$ で並べ替えて、$F$ から $F$ への自然な変換を手動で数えます。
3. パッケージ `functors` の関数 `SetNats` を使用して、両方の答えを確認してください。
:::

::: exercise exr:fnt-lean-iso {level=2 lean=true}
Mathlib では、関手 `F : C ⥤ D` は射 `f` に対して `F.map f` として作用し、法則は `F.map_id` と `F.map_comp` です。 Prove one half of @prop:fnt-preserves-iso:

```lean
import Mathlib.CategoryTheory.Iso
open CategoryTheory

example {C D : Type*} [Category C] [Category D] (F : C ⥤ D) {X Y : C} (f : X ⟶ Y) [IsIso f] :
    F.map f ≫ F.map (inv f) = 𝟙 (F.obj X) := by
  sorry
```

次に、残りの半分を `F.map (inv f) ≫ F.map f` と述べて証明します。 Mathlib has the whole proposition as `Functor.map_isIso`.
:::

::: lean exr:fnt-lean-iso
:::

::: exercise exr:fnt-no-dual-fields {level=3}
$K$ を $3$ を超える要素を持つフィールドとします。 $\mathbb{Q}$ の代わりに $K$ よりも @thm:fnt-no-natural-dual を証明します。$c \neq 0$ と $c^2 \neq 1$ を含む $c \in K$ が存在することを示し、$K$ のマップ $x \mapsto cx$ を使用します。 Where does the proof use the size of $K$?
:::

::: exercise exr:fnt-mono-components {level=3}
$\alpha \colon F \Rightarrow G$ を $[\mathcal{C}, \mathcal{D}]$ の射とし、各コンポーネント $\alpha_X$ が $\mathcal{D}$ の単射となるようにします。 Show that $\alpha$ is a monomorphism of $[\mathcal{C}, \mathcal{D}]$.次に、準同型の双対命題を述べて証明します。
:::

::: exercise exr:fnt-whiskering {level=3}
$\alpha \colon F \Rightarrow G$ を $F, G \colon \mathcal{C} \to \mathcal{D}$ に、$\beta \colon H \Rightarrow K$ を $H, K \colon \mathcal{D} \to \mathcal{E}$ にします。

1. $\beta \ast \alpha = K\alpha \circ \beta F = \beta G \circ H\alpha$ を表示します。
2. Show that $\beta \ast \alpha$ is natural.
3. パート 1 から @thm:fnt-interchange と、両側をひげで書くことによって $\delta$ の自然性を推定します。
:::

::: exercise exr:fnt-transpose-inverse {level=3}
Let $n \ge 1$, and consider the functor $\mathrm{GL}_n \colon \mathsf{CRing} \to \mathsf{Grp}$.

1. エントリを計算して、$n = 2$ に対する @prop:fnt-determinant を証明します。
2. マップ $A \mapsto (A^{\mathsf T})^{-1}$ が $\mathrm{GL}_n$ からそれ自体への自然な同型写像を形成することを示します。
3. マップ $A \mapsto A^{\mathsf T}$ は、$n \ge 2$ および $R \neq 0$ のときの群の準同型ではないため、$\mathrm{GL}_n$ からそれ自体への自然な変換の構成要素ではないことを示します。
:::

::: exercise exr:fnt-identity-nats {level=3}
1. $n \in \mathbb{Z}$ にしましょう。マップ $a \mapsto na$ が $\mathsf{Ab}$ の恒等関手からそれ自体への自然な変換を形成することを示します。
2. $\mathsf{Ab}$ の恒等関手からそれ自体へのすべての自然変換 $\alpha$ が、$n = \alpha_{\mathbb{Z}}(1)$ を使用してこの形式であることを示します。 ($1$ を $a$ に送信する準同型 $\mathbb{Z} \to A$ を使用します。)
3. $\mathsf{Grp}$ では、同じ引数によりマップ $g \mapsto g^n$ のみが残ることを示します。 $g \mapsto g^n$ が $n = 0$ と $n = 1$ についてのみすべての群の準同型であることを示します。 ($a$ と $b$ の自由グループの $(ab)^n$ と $a^n b^n$ を比較してください。) どの $n$ について、$S_3$ の準同型写像ですか?
:::

::: exercise exr:fnt-character-dual {level=4 source=eilenbergmaclane1945}
アイレンバーグとマクレーンの自然同型の最初の例の中には、二重空間 [@eilenbergmaclane1945] の代わりに文字グループを使用したグループの例があります。有限アーベル群 $A$ の場合、点ごとの合計の下のアーベル群 $\widehat{A} = \operatorname{Hom}(A, \mathbb{Q}/\mathbb{Z})$ とします。

1. $A \mapsto \widehat{A}$ が有限アーベル群からそれ自体への反変関手であることを示します。
2. マップ $A \to \widehat{\widehat{A}}$、$a \mapsto (\chi \mapsto \chi(a))$ が恒等関手からの自然な変換を形成することを示します。巡回群の $\widehat{A}$ を計算し、A3、第 8 章を使用して、それぞれが同型であることを示します。
3. @thm:fnt-no-natural-dual と同様に、有限アーベル群の同型写像に対して自然な同型写像 $A \to \widehat{A}$ の族はないことを示します。 ($\mathbb{Z}/5$と$x \mapsto 2x$を使用してください。)
:::

::: exercise exr:fnt-center-category {level=4 source=maclane1998}
カテゴリ $\mathcal{C}$ の中心は、$1_{\mathcal{C}}$ から $1_{\mathcal{C}}$ [@maclane1998] への自然な変換のクラスです。

1. 垂直合成では中心がモノイドであり、可換であることを示します。 (4 つの関手すべてが $1_{\mathcal{C}}$ に等しい @thm:fnt-interchange を使用します。)
2. $\mathsf{B}G$ の中心がグループ $G$ の中心であることを示します。
3. $R$ を可換環とする。 @exr:fnt-identity-nats のように、$R$ の要素を乗算して、$\mathsf{Mod}_R$ の中心が $R$ と全単射であることを示します。
:::

## それについて話してください

- アイレンバーグとマクレーンは、関手を定義するためにカテゴリを定義し、自然な変換を定義するために関手を定義したと述べました。 @thm:fnt-double-dual の二重双対の例が理論全体を構築するのに十分な理由になるかどうか、友人と話し合ってください。
- A2さんは同型$V \to V^{*}$は「基底に依存する」と述べています。 @thm:fnt-no-natural-dualさんは不自然だと言います。これらは同じ声明ですか?マップが選択に依存しており、それでも自然であるケースを見つけてください。
- 関手 $\pi_0$ を、パス コンポーネントは知っているがカテゴリは知らない人に教えてください。まず円と線が同相ではないことを証明してもらいます。次に、1 点を削除した 2 つのスペースの $\pi_0$ に @prop:fnt-preserves-iso を適用して、同じ仕事をする方法を示します。
- グループ アクションは関手 $\mathsf{B}G \to \mathsf{Set}$ です。軌道、スタビライザー、不動点など、第 4 章の A3 のどの概念が関手と自然変換のみで記述できるかを議論します。
- 小規模プロジェクト: パッケージ `functors` を使用して、最大 $8$ の順序のグループを構築します。各グループ $G$ について、$\mathsf{B}G$ の単位関手からそれ自体への自然変換を数え、中心の次数と比較します。
