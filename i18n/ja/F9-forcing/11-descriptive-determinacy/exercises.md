---
title: 演習
---

実数は $\mathcal{N}$ の要素です。他の理論が指定されていない場合、演習では ZFC を使用します。

::: exercise exr:dsdt-six-moves {level=1}
2 人のプレーヤーが順番に 6 ビットを書き込み、私が始めます。 1 の数が $4$ で割り切れれば、プレイヤー I の勝ちです。誰が勝利戦略を持っているでしょうか？あげてください。 II が始まると何が変わりますか?
:::

::: exercise exr:dsdt-rationals {level=1}
有理数の集合 $\mathbb{Q}$ が $\mathbb{R}$ の部分集合 $\boldsymbol{\Sigma}^0_2$ であり、$\boldsymbol{\Pi}^0_2$ ではないことを示します。 ($\mathbb{R}$のクラスの定義は同じです。)
:::

::: exercise exr:dsdt-finite-win {level=1}
$A \subseteq \mathcal{N}$ を有限とします。 $G(A)$のIIの必勝法を教えてください。 IIの何手目が重要ですか？可算集合 $A$ とその要素のリストについても同じことを行います。
:::

::: exercise exr:dsdt-singletons {level=1}
$a \in \mathcal{N}$ にしましょう。 $\{a\}$ が閉じていることを示します。そのツリー、つまりすべての $x \restriction n$ と $x \in \{a\}$ のセットを説明します。 $T$ の各ノードがブランチの初期セグメントである場合、$\omega$ 上のどのツリー $T$ について、$[T]$ には 1 つの要素しかありませんか?
:::

::: exercise exr:dsdt-countable-operations {level=2}
$A_0, A_1, \dots$ を、@def:dsdt-projective と同様に、閉集合 $F_i$ を持つ実数の解析集合とする。射影が $\bigcup_i A_i$ および $\bigcap_i A_i$ である閉集合を与えます。プログラムやコードは使用しないでください。可算選択をどこで使用しますか?
:::

::: exercise exr:dsdt-no-universal-borel {level=2}
実数の各 Borel セットがセクション $U_a$ となるような Borel セット $U \subseteq \mathcal{N}^2$ が存在しないことを示します。これが @prop:dsdt-borel-strict と矛盾しないのはなぜですか?
:::

::: exercise exr:dsdt-borel-continuum {level=2}
$B$ を実数の不可算ボレル集合とする。 ZF で可算選択を使用して、$B$ と $\mathcal{N}$ の間に全単射があることを示します。次に、実数の $2^{\aleph_0}$ Borel セットと $2^{2^{\aleph_0}}$ セットのみが存在することを ZFC で示します。
:::

::: exercise exr:dsdt-cantor-bendixson {level=2}
$F \subseteq \mathcal{N}$ を閉じ、$T$ を $x \in F$ を持つすべての $x \restriction n$ の集合とする。ツリー $S$ の場合、$S'$ を、$S$ に 2 つの拡張があり、どちらももう一方を拡張しないノード $s \in S$ のセットとします。 $T_0 = T$、$T_{\alpha + 1} = (T_\alpha)'$、および$T_\lambda = \bigcap_{\alpha < \lambda} T_\alpha$を制限$\lambda$にします。

1. 一部の $\alpha < \omega_1$ に対して $T_\alpha = T_{\alpha + 1}$ を表示します。このツリーを $T_\infty$ と呼びます。
2. $[T_\alpha] \setminus [T_{\alpha + 1}]$ が $\alpha$ ごとに数えられることを示します。
3. 表示: $T_\infty = \emptyset$ の場合、$F$ は可算であり、$T_\infty \ne \emptyset$ の場合、$[T_\infty]$ は $F$ の完全なサブセットです。最大 1 つの $1$ を含む $x \in \mathcal{C}$ のセットの $T_1$ および $T_2$ を検索します。
:::

::: exercise exr:dsdt-codes-of-omega {level=2}
$W$ を、$(\omega, <_x)$ の注文タイプ $\omega$ を持つ $x \in \mathrm{WO}$ のセットとする。数値ではなく量化子のみを使用する $W$ の定義を作成し、$W$ を含む Borel 階層のレベルを見つけます。 @prop:dsdt-woと比較してください。
:::

::: exercise exr:dsdt-other-first {level=2}
$A \subseteq \mathcal{N}$ の場合は $A^+ = \{x \in \mathcal{N} : (x_1, x_2, x_3, \dots) \notin A\}$ とします。 $G(A^+)$ が決定された場合にのみ、$G(A)$ が決定されることを示し、どちらがどのゲームに勝つかを言います。次に、$G(A)$ と $G(\mathcal{N} \setminus A)$ の両方に勝つようなセット $A$ を見つけます。
:::

::: exercise exr:dsdt-ad-no-wellorder {level=2}
ZF では $\mathsf{AD}$ を使用して作業し、@thm:dsdt-perfect-set-game のみを使用します。実数が適切な順序を持っていると仮定します。 $A$ も $\mathcal{C} \setminus A$ も完全な部分集合を持たず、矛盾が生じないように集合 $A \subseteq \mathcal{C}$ を構築します。
:::

::: exercise exr:dsdt-ad-choice {level=2 source=mycielski1964}
$\mathsf{AD}$ を使用して ZF で作業します。 $A_0, A_1, A_2, \dots$ を空でない実数セットとする。 II の勝利戦略がすべての $n$ に対して $f(n) \in A_n$ を含む関数 $f$ を与えるゲームを見つけてください。ファミリ $(A_x)_{x \in \mathcal{N}}$ または実数で構成されていないセットに対して証明が機能しないのはなぜですか?
:::

::: exercise exr:dsdt-real-in-l {level=3}
「各実数は $\mathbf{L}$ にある」という文が $\Pi^1_3$ であることを示します。次に、ZFC で表示します。ZFC で $\Sigma^1_2$ または $\Pi^1_2$ 文と同等である場合、ZFC には可算推移モデルがありません。
:::

::: exercise exr:dsdt-coanalytic-thin {level=3 source=moschovakis2009}
この演習は @prop:dsdt-l-thin-set を証明します。 $\mathbf{V} = \mathbf{L}$ と仮定します。 $D$ を $\delta < \omega_1$ のセットとし、$\sigma^+$ が $L_\delta$ で true となり、$L_\delta$ の各要素がパラメーターなしの式で $(L_\delta, \in)$ で定義できるようにします。 $\delta \in D$ の場合、$t_\delta \in \mathcal{C}$ を、$L_\delta$ で真となる文の数の集合の特性関数とします。 $A = \{t_\delta : \delta \in D\}$にしましょう。

1. $\delta \mapsto t_\delta$ が単射であることを示します。
2. $D$ が不可算であることを示します。 $D$ のすべてのメンバーが何らかの可算順順序数より小さいと仮定し、$\gamma$ をそのような最小の順順序数とし、$L_{\omega_2}$ の定義可能な要素を調べます。
3. $t \in \mathcal{C}$ の場合、$t$ に従って要素を定義する式から、$\omega$ 上に構造 $H_t$ を構築します。 $A$ が $\Pi^1_1$ であることを示します。
4. $P \subseteq A$ が完全であると仮定します。順序数 $\delta$ と $t_\delta \in P$ が $\omega_1$ より下に制限されていないことを示します。 $\mathrm{WO}$ は分析的であり、矛盾していると結論付けます。
:::

::: exercise exr:dsdt-covering-game {level=3 source=mycielskiswierczkowski1964}
$\mathsf{AD}$ を使用して ZF で作業します。 $A \subseteq \mathcal{C}$ の場合、$\mu^*(A)$ を開集合 $O \supseteq A$ に対する $\mu(O)$ の下限とします。 $\varepsilon > 0$ を合理的とします。 *カバー ゲーム* プレーヤーでは、ビット $x_0, x_1, \dots$ をプレイしています。彼の手番号 $n$ では、プレーヤー II は、基本セット $[s]$ と $\mu(O_n) \le \varepsilon / 4^{n + 1}$ の有限和集合であるセット $O_n$ をプレイします。 $x = (x_0, x_1, \dots) \in A$ と $x \notin \bigcup_n O_n$ の場合、プレイヤー I が勝ちます。

1. これを $\omega$ でゲームとしてコーディングします。
2. 表示: II に勝利戦略がある場合、$\mu^*(A) \le \varepsilon$。
3. 表示: 勝利戦略がある場合、$A$ には null セットではない分析セットが含まれます。
4. $A \subseteq \mathcal{C}$ を任意のセットとします。 $B \setminus A$ に正の測度の解析セットが含まれないようなボレル集合 $B \supseteq A$ を見つけ、$A$ が測定可能であることを示します。
:::

::: exercise exr:dsdt-delta-two {level=4 source=moschovakis2009}
この演習では、$A \subseteq \mathcal{N}$ が $\boldsymbol{\Delta}^0_2$ の場合、$G(A)$ が決定されることを段階的に証明します。ポジション $p$ の場合、$p$ から始まるゲームを $G(A, p)$ とします。 $G(A)$ が決まらないとし、$G(A, p \restriction i)$ と $i \le \operatorname{len}(p)$ の各ゲームが決まらないような位置 $p$ の集合を $S$ とする。

1. $S$ が各ノードの拡張がより長いツリーであることを示します。 $p \in S$ の動きがある場合、$p^\frown m \notin S$ の $p^\frown m$ の動きについて何を知っていますか?
2. 空間 $[S]$ のベア圏定理を使用して、$[S] \cap [p] \subseteq A$ または $[S] \cap [p] \cap A = \emptyset$ などの $p \in S$ を見つけます。
3. $[S] \cap [p] \subseteq A$ にしましょう。 $G(A, p)$ で勝利戦略を持っていることを示してください。 II がいる限り、彼女は $S$ に留まります。 II が $S$ を離れたら、彼女は何をしますか?
4. 証明を終えてください。 $\boldsymbol{\Sigma}^0_2$ セット $A$ のどこで失敗しますか?
:::

::: exercise exr:dsdt-ones-program {level=2 compute=true}
$n$ ビットの 1 の数が $m$ で割り切れる場合、プレイヤー I の勝ちです。パッケージ `examples/F9/games` を使用するか、独自のプログラムを作成して、すべての $m \le 8$ と $n \le 20$ の勝者を見つけてください。ルールを述べてそれを証明します。 ($m \ge 2$ については、偶数と奇数の $n$ を個別に確認してください。)
:::

::: exercise exr:dsdt-lean {level=2 lean=true}
有限ゲーム ツリーは、勝者を指定するリーフ、または有限数で少なくとも 1 つの次のツリーを持つノードです。このタイプはLeanで定義します。プレーヤー I またはプレーヤー II が順番に移動して勝利を強制法できることの意味を定義します。 2 つのうち 1 つが正確​​にできることを証明してください。なぜこれが有限ツリー上のオープン ゲームの定理なのでしょうか?
:::

## それについて話してください

- *友達に説明してください。* II が 5 ビットでゲームに負ける理由を @fig:dsdt-opening で説明してください。次に、II が勝つようにゲームを変更し、友人に計画を見つけてもらいます。
- ある人は、「選択の公理は真で、決定の公理は偽であるため、決定は面白くない」と言います。あなたは何と答えますか？クラス $\mathbf{L}(\mathbb{R})$ を使用します。
- *教えてください。* 間隔をあけて、描かれたライン上でバナハ・マズール ゲームをプレイしてください。プレイヤー II はすべての有理数を避けたいと考えています。彼の計画を説明している文はどれですか?
- 強制法ではリーマン予想を決定することはできませんが、両方向のCHを決定します。では、CH は何か本当のことについての質問なのでしょうか？ 「はい」の引数と「いいえ」の引数を 1 つ集めます。
- プロジェクト: 勝者が *最も長いブロック* に依存するゲームにパッケージを拡張します。どのくらいの長さで勝つことができますか?あなたの発見のうちどれを証明できますか?
