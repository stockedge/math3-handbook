---
title: 演習
---

::: exercise exr:absm-union {level=1}
1. $A = V_3$ に対して $\bigcup A$ を計算し、和集合の公理が $V_4$ で真であることを示します。
2. 推移集合 $\{0, 1, \{1\}, \{1, \{1\}\}\}$ では false であることを示します。
:::

::: exercise exr:absm-code {level=1}
$\{0, \{1\}\}$ のコードを見つけます。コード 20 を持つセットはどれですか? 2 つのセットのうち 1 つは推移的ですか?
:::

::: exercise exr:absm-natural {level=1}
「$x$は自然数」を$\Delta_0$の式として書きます。次に、$x = \{1\}$ に対して false となる数式の部分を見つけます。
:::

::: exercise exr:absm-pairing-infinity {level=1}
ペアリングの公理が true であり、無限の公理が false である推移的な集合を見つけます。このような集合は有限であり得るでしょうか?
:::

::: exercise exr:absm-onto {level=2}
「$f$は$a$から$b$への関数」を$\Delta_0$の式として書きます。要素 $f, a, b$ を持ち、推移的ではない集合 $M'$ を見つけます。式は $\mathbf{V}$ で true、$M'$ で false になります。
:::

::: exercise exr:absm-countable {level=2}
$M \subseteq N$ を ZFC の推移モデルとする。

1. $x \in M$ を $M$ で数えられるものとします。 $x$ が $N$ で可算であることを示します。
2. 可算 $M$ および $N = \mathbf{V}$ については、逆が失敗する可能性があることを示します。 $x$ には順序数を使用します。
3. 「$x$は数えられない」はどちらの方向に向かうのでしょうか？
:::

::: exercise exr:absm-h-omega {level=2}
$H(\omega) = V_\omega$ を証明してください。このセットの中で、ZFC のどの公理が偽ですか?
:::

::: exercise exr:absm-h-omega-one {level=2}
$|H(\omega_1)| = 2^{\aleph_0}$ を証明してください。上限については、$\omega$ から $f(0) = x$ を使用して $\{x\} \cup \operatorname{TC}(x)$ に関数 $f$ を取得し、$\omega$ 上のリレーション $\{(m, n) : f(m) \in f(n)\}$ によって $x \in H(\omega_1)$ をコード化します。
:::

::: exercise exr:absm-v-omega-one {level=2}
$V_{\omega_1}$ で置換の公理が偽であることを示します。 $\omega$ のすべての整次数のセットを使用します。
:::

::: exercise exr:absm-intersection {level=2}
$M$ と $N$ を、ペアリングの公理が真である推移集合とする。

1. すべての $a, b \in M$ が $\{a, b\} \in M$ であり、$N$ も同じであるとします。 $M \cap N$ でペアリングが true であることを示します。
2. $N_0 = \{0, 1, \{1\}\}$、$N_{n+1} = N_n \cup \{N_n\}$、$N = \bigcup_n N_n$とします。 $\omega$ と $N$ ではペアリングが true、$\omega \cap N$ では false であることを示します。
:::

::: exercise exr:absm-cofinality {level=2}
$M \subseteq N$ を ZFC の推移モデルとし、$\lambda \in M$ を極限順順序数とします。

1. $\operatorname{cf}^N(\lambda) \le \operatorname{cf}^M(\lambda)$ を表示します。したがって、「$\lambda$ は通常の枢機卿です」は、$N$ から $M$ に下がります。
2. 2 つの共終性が異なる例を示します。
:::

::: exercise exr:absm-height {level=2}
$M$ を推移集合とし、$\alpha$ を $M$ にない最小順順序数とします。

1. $\alpha = M \cap \mathbf{Ord}$ を表示します。 $M = V_{\omega + \omega}$ および $M = H(\omega_1)$ の $\alpha$ を検索します。
2. べき乗集合公理のない ZF の公理が $M$ で真であるとします。 $\alpha$ が順順序数の和、積、べき乗の下で閉じていることを示します。 $\alpha$ を $\omega^\omega$ にすることはできますか?
:::

::: exercise exr:absm-compute {level=2 compute=true}
最大 6 つの要素を持つ $V_4$ の空でない推移的なサブセットは小規模なモデルです。これらのセットをプログラムでリストするか、`examples/F9/models` パッケージを使用します。各サイズ何個ありますか？各公理はいくつ当てはまるでしょうか?公理を最も多く満たすものはどれですか?
:::

::: exercise exr:absm-lean {level=2 lean=true}
Mathlib は、順序ペアを `ZFSet.pair x y = {{x}, {x, y}}` によって定義します。補題 `ZFSet.rank_singleton` および `ZFSet.rank_pair` は、$\{x\}$ および $\{x, y\}$ のランクを与えます。 `ZFSet.pair x y` のランクが $\max(\operatorname{rank}(x), \operatorname{rank}(y)) + 2$ であることをLeanで証明します。
:::

::: exercise exr:absm-wrong-numbers {level=3}
$\Lambda$ を、拡張性と無限大を含み、十分に長い ZF の定理の有限リストとする。 $(M, E)$を$\Lambda$が真となる関係を持つ集合とする。 $(M, E)$ が $\omega$ に取る要素には $\omega^M$ と書きます。関係 $E$ を持つ $M$ と $n \mathrel{E} \omega^M$ の要素 $n$ が $\omega$ と同型でない場合、モデルは間違った自然数を持ちます。

1. 十分に根拠のある関係 $E$ を持つモデルが間違った自然数を持たないことを示します。
2. コンパクト性定理を使用して、$\Lambda$ に間違った自然数を持つモデルがあることを示します。
:::

::: exercise exr:absm-inaccessible-ctm {level=3}
アクセスできない基数がある場合、ZFC のすべての公理が真である可算推移集合が存在することを示します。これが集合に関する 1 つの文であるという証明はどこに必要ですか?
:::

::: exercise exr:absm-least-model {level=3}
ある $V_\alpha$ が ZFC のモデルであると仮定し、$\alpha$ をそのような最小の順序数とします。 $\operatorname{cf}(\alpha) = \omega$ を証明してください。共終性が大きい場合は、最高値 $\beta$ に対して $V_\beta \preccurlyeq V_\alpha$ となるように、$\alpha$ の下に順序数 $\beta_0 < \beta_1 < \cdots$ を構築します。
:::

::: exercise exr:absm-quine-atom {level=4 source=rieger1957}
私たちは ZF で作業し、$x = \{x\}$ というセットで世界を構築します。 $F$ を、$0$ と $1$ を交換し、他のすべてのセットを固定したままにするクラス関数とします。 $x \mathrel{E} y \iff x \in F(y)$ で新しいリレーションを定義します。式 $\varphi$ の場合、$\in$ の代わりに $E$ を使用して、$\varphi^E$ を $\varphi$ とします。

1. $0$ が $x \mathrel{E} 0$ とセットされた唯一の $x$ であることを示します。新しい世界で空のセットはどれですか?
2. 各セット $s$ に対して、すべての $x$ に対して $x \mathrel{E} y \iff x \in s$ となる $y$ が 1 つだけ存在することを示します。拡張性は $E$ に当てはまると結論付けます。
3. $\sigma^E$ をペアリング、ユニオン、電源セット、分離、交換に使用できることを証明します。
4. $\sigma^E$ が無限であることを証明します。選択が true の場合は、素のファミリの形式で $E$ について証明します。
5. 結論: ZF が一貫している場合、根拠のない ZF は文 $\exists x\, (x = \{x\})$ と一貫しています。
:::

## それについて話してください

- 可算集合が実線が不可算であるとどのように言えるのかを友人に説明してください。どの機能が欠けていますか?
- あなたの日常の数学のどの概念が絶対的で、どれがそうではありませんか?そのうちの10個を並べ替えます。
- *教えてください。* $V_4$ を使用して、推移集合で拡張性が真である理由、およびペアリングが失敗する理由を示してください。
- プロジェクト: 最大 4 つの要素を含む推移集合を描画し、それぞれの中でどの公理が真であるかをマークします。
