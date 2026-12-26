---
title: 米田埋め込み
---

オブジェクトごとに 1 つあるホム関手 $\operatorname{Hom}(-, X)$ は、1 つの関手の値です。このセクションでは、この関手が何も失わないことを示します。小さなカテゴリは、等価になるまで完全なサブカテゴリとしてプレシーブのカテゴリ内に収まります。グループの場合、これはケイリーの定理であり、ポセットの場合、これはダウンセット埋め込みです。

## 埋め込み

射 $h \colon X \to X'$ は、自然変換 $\operatorname{Hom}(-, h) \colon \operatorname{Hom}(-, X) \Rightarrow \operatorname{Hom}(-, X')$、$g \mapsto h \circ g$ を与えます。 $\operatorname{Hom}(-, h' \circ h) = \operatorname{Hom}(-, h') \circ \operatorname{Hom}(-, h)$ と $\operatorname{Hom}(-, 1_X)$ が単位なので、これは関手です。

::: definition def:yon-embedding (米田埋め込み)
$\mathcal{C}$ を小さいものとします。 **Yoneda 埋め込み**は、$\mathsf{y}(X) = \operatorname{Hom}(-, X)$ および $\mathsf{y}(h) = \operatorname{Hom}(-, h)$ を含む関手 $\mathsf{y} \colon \mathcal{C} \to [\mathcal{C}^{\mathrm{op}}, \mathsf{Set}]$ です。
:::

::: lean def:yon-embedding
:::

::: theorem thm:yon-embedding (米田埋め込みは完全に忠実です)
$\mathcal{C}$ を小さいものとします。関手 $\mathsf{y}$ は完全に忠実です。すべてのオブジェクト $X$ および $X'$ について、マップ $h \mapsto \operatorname{Hom}(-, h)$ は $\operatorname{Hom}(X, X')$ から $\operatorname{Nat}(\operatorname{Hom}(-, X), \operatorname{Hom}(-, X'))$ への全単射です。
:::

::: proof
@cor:yon-hom により、各自然変換 $\operatorname{Hom}(-, X) \Rightarrow \operatorname{Hom}(-, X')$ は、正確に 1 つの $h \colon X \to X'$ に対して $\operatorname{Hom}(-, h)$ になります。これは、地図が全射的かつ単射的であることを示しています。
:::

::: lean thm:yon-embedding
:::

したがって、$\mathcal{C}$ は、表現可能なプレシーブである一部の $\operatorname{Hom}(-, X)$ と同型のプレシーブ上の $[\mathcal{C}^{\mathrm{op}}, \mathsf{Set}]$ の完全なサブカテゴリと同等です。 $\mathsf{y}$ は完全に忠実であり、そのような各プレシーフはその画像内のオブジェクトと同型であるため、これは @thm:eqv-criterion に続きます。グループは順列のグループであるため、小さなカテゴリは、同等になるまで、$\mathsf{Set}$ への関手のカテゴリの完全なサブカテゴリです。

@fig:yon-embedding は、1 つの射 $a \colon 0 \to 1$ を使用して、カテゴリ $\mathsf{2}$ の $\mathsf{y}$ を描画します。 $\mathsf{2}$ のプレシーフはマップ $F(a) \colon F(1) \to F(0)$ です。プレシーフ $\mathsf{y}(0)$ は $\operatorname{Hom}(1, 0) = \varnothing$ から $\operatorname{Hom}(0, 0) = \{1_0\}$ までのマップであり、$\mathsf{y}(1)$ は $\{1_1\}$ から $\{a\}$ までのマップです。 $\{1_1\}$ から $\varnothing$ に移行するマップはないため、$\mathsf{y}(0)$ から $\mathsf{y}(1)$ への自然な変換は 1 つあり、元に戻ることはありません。 @thm:yon-embedding が言うように、これらのカウントは $\mathsf{2}$ のホームセットのサイズです。

::: figure fig:yon-embedding {fig=f6-yon-embedding width=0.85}
カテゴリ $\mathsf{2}$ の米田埋め込み。左: カテゴリ $\mathsf{2}$ と $a \colon 0 \to 1$。右：そのイメージ。各プレシーフは、上の $F(1)$ と下の $F(0)$ の 2 つのセットとして描画され、マップ $F(a)$ が下になります。アクセント矢印は $\mathsf{y}(a)$ で、オブジェクト $0$ にコンポーネント $1_0 \mapsto a$ があります。プログラムは、$\mathsf{y}(0)$ と $\mathsf{y}(1)$ の間の両方向およびそれぞれからそれ自体への自然な変換をリストし、$\mathsf{2}$ のオムセットのサイズである $1$、$0$、$1$、および $1$ を見つけます。
:::

## 同型オブジェクト

完全に忠実な関手は同型を反映します (@lem:eqv-reflect)。米田の埋め込みの場合、証明はサイズの条件なしで機能します。

::: corollary cor:yon-iso (同型ホム関手を持つオブジェクト)
$\mathcal{C}$ を局所的な小さなカテゴリとし、$X$ と $X'$ をオブジェクトとしましょう。次に、$\operatorname{Hom}(-, X) \cong \operatorname{Hom}(-, X')$ のときにちょうど $X \cong X'$ になります。より正確には、各自然同型 $\operatorname{Hom}(-, X) \Rightarrow \operatorname{Hom}(-, X')$ は、ちょうど 1 つの同型 $h \colon X \to X'$ の $\operatorname{Hom}(-, h)$ になります。
:::

::: proof
$h$ が同型の場合、$\operatorname{Hom}(-, h^{-1})$ は $\operatorname{Hom}(-, h)$ の逆になります。逆に、$\alpha$ を逆 $\beta$ との自然同型写像とします。一部の $h \colon X \to X'$ および $k \colon X' \to X$ については、@cor:yon-hom、$\alpha = \operatorname{Hom}(-, h)$、および $\beta = \operatorname{Hom}(-, k)$ による。次に、$\operatorname{Hom}(-, k \circ h) = \beta \circ \alpha$ が ID であり、$\operatorname{Hom}(-, 1_X)$ です。 @cor:yon-hom、$k \circ h = 1_X$の一意性により。同じく$h \circ k = 1_{X'}$。
:::

::: lean cor:yon-iso
:::

したがって、オブジェクトは、その合成物を含む射影によって同型に固定されます。それからの射は、同じ方法で適用される @cor:yon-covariant によって同じことを行います。これは、この章の冒頭の文の正確な形式です。

## グループ、ポーズセット、グラフ

@sec:yon-cayley の 2 つのカテゴリについて、定理は 2 つの埋め込みを返します。

::: example ex:yon-embedding (グループ、ポセット、グラフの埋め込み)
1. *グループ。* $\mathcal{C} = \mathsf{B}G$ にしましょう。次に、$\mathsf{y}(\ast)$ は、乗算によって右側に作用する $G$ を備えた $G$ であり、自然変換 $\mathsf{y}(\ast) \Rightarrow \mathsf{y}(\ast)$ は、マップ $\sigma \colon G \to G$ と $\sigma(h g) = \sigma(h) g$ になります。 @thm:yon-embedding によって、それらは $g$ ごとに 1 つずつマップ $\mathsf{y}(g) = \lambda_g$ になり、$\mathsf{y}$ は合成を保存するため、$g \mapsto \lambda_g$ はそれらの同型写像になります。 @thm:yon-cayleyです。各 $\lambda_g$ は $G$ の全単射であるため、$G$ は $S_G$ の部分群と同型であり、これが Cayley の定理です。
2. *ポーズ。* $\mathcal{C}$ をポーズセット $P$ のカテゴリとします。次に、$\mathsf{y}(x)(y)$ には、$y \le x$ の場合は 1 つの要素があり、それ以外の場合は要素がありません。したがって、$\mathsf{y}(x)$ は $\mathord{\downarrow} x$ のダウンセットであり、@ex:yon-lemma と同様にプレシーフとして記述されます。このような 2 つのプレシーブの間には、自然な変換は最大でも 1 つあり、最初のダウンセットが 2 番目のダウンセットの中にある場合には、まさに 1 つあります。つまり、@thm:yon-embedding は、$\mathord{\downarrow} x \subseteq \mathord{\downarrow} x'$ のときに $x \le x'$ と正確に言います。 @prop:yon-down-setsです。
3. *グラフ。* 平行ペアでは、$\mathsf{y}(0)$ は 1 つの頂点で、$\mathsf{y}(1)$ は 2 つの異なる端を持つ 1 つのエッジです。グラフには $\mathsf{y}(0)$ から $\mathsf{y}(1)$ までの 2 つの射があり、頂点をエッジのソースまたはターゲットに送信します。 $\mathsf{y}(u)$と$\mathsf{y}(v)$です。
:::

テスト `TestEmbeddingIsFullyFaithful` は、3 つの有限カテゴリ (並列ペア、$12$ の約数、および $\mathsf{B}S_3$) のすべてのオブジェクトの自然変換 $\mathsf{y}(x) \Rightarrow \mathsf{y}(x')$ をカウントします。各カウントは $\operatorname{Hom}(x, x')$ のサイズです。テスト `TestCayley` は、$S_3$ のパート 1 をチェックします。変換は 6 つあり、$g$ の変換は $g$ による左乗算であり、$g \mapsto \lambda_g$ は単射準同型 $S_3 \to S_6$ です。

## 大カテゴリ

関手 カテゴリ $[\mathcal{C}^{\mathrm{op}}, \mathsf{Set}]$ には、小さい $\mathcal{C}$ (@def:fnt-functor-category) が必要です。 $\mathsf{Set}$ や $\mathsf{Grp}$ などの大きなカテゴリの場合、2 つのプレシーブ間の自然な変換によって適切なクラスが形成されるため、プレシーブは局所的に小さなカテゴリを形成しません。米田補題にはこれは必要ありません。 $\operatorname{Nat}(\operatorname{Hom}(-, X), F)$ とセットの $F(X)$ を 1 ペアずつ比較します。したがって、@thm:yon-lemma、@cor:yon-hom、および @cor:yon-iso のパート 1 は、すべての局所的な小さなカテゴリに当てはまります。次のセクションでは、これらをどのように使用するかについて説明します。

::: check chk:yon-embedding
1. $\mathcal{C}$ をオーダー $0 < 1 < 2$ のカテゴリ $\mathsf{3}$ とします。プレシーフ $\mathsf{y}(1)$ を 3 つのセットと 2 つのマップとして記述します。
2. $G = \mathbb{Z}/3$ にしましょう。 $G$ のそれ自体へのマップとして $\mathsf{y}(1)$ を書き込み、それが正しい乗算のたびに可換であることを確認します。
3. $M$ をモノイドとします。 $\mathsf{B}M$ に対して @thm:yon-embedding を使用して、$M$ が合成付きでマップ $M \to M$ のモノイドと同型であることを示します。これらのマップは全単射でなければなりませんか?
:::
