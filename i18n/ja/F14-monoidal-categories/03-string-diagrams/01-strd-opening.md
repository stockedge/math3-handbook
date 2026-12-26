---
title: 1 つの写真、2 つの公式
---

$i = 1, 2, 3, 4$ に対する 4 つの射 $f_i \colon A_i \to B_i$ を取得し、4 つのボックスを並べて描きます。数式は、任意の順序でボックスを 1 つずつ適用します。これにより、$4! = 24$ の式が得られます。そのうちの 1 つは次のとおりです。
$$ (1 \otimes 1 \otimes 1 \otimes f_4) \circ (1 \otimes 1 \otimes f_3 \otimes 1) \circ (1 \otimes f_2 \otimes 1 \otimes 1) \circ (f_1 \otimes 1 \otimes 1 \otimes 1) . $$
交換法により、24 はすべて $f_1 \otimes f_2 \otimes f_3 \otimes f_4$ に相当します。写真には箱の順序はありません。

しかし、この絵は 1 つの射を表しているでしょうか? 4 つのことが未解決のままになります。

1. ※ご注文について※ 2箱並べてのご注文は2回までとなります。
2. *括弧。* 3 つのストランド $A$、$B$、$C$ は、$(A \otimes B) \otimes C$ または $A \otimes (B \otimes C)$ を意味します。
3. *単位。* 単位オブジェクト $I$ は描画されません。射 $f \colon A \to I$ はその下にストランドがないボックスであり、$g \colon I \to B$ はその上にストランドがないボックスです。
4. *曲線。* 紙の上では、ストランドは曲線です。数式には曲線がありません。

3番目のポイントには驚きがあります。 $f \colon A \to I$ を $g \colon I \to B$ の上に置きます。写真は$g \circ f$です。ここで、$g$ を $f$ の上に持ち上げる場合、左側または右側のストランド $A$ を通過する必要があります。
$$ g \circ f , \qquad (1_B \otimes f) \circ (g \otimes 1_A) , \qquad (f \otimes 1_B) \circ (1_A \otimes g) . $$ {#eq:strd-three-orders}
これらは、ユニット マップまでの 2 つのボックスに対する 3 つの公式です。したがって、ストランドのないボックスについても説明するルールが必要です。

@sec:strd-diagrams と @sec:strd-interchange は順序を処理し、@sec:strd-value は括弧と単位を追加し、@sec:strd-isotopy は曲線を処理します。最後の 3 つのセクションでは写真を使用します。 @sec:f14-how-to-use で修正されたものとして読み取ります。$g$ の上の $f$ は $g \circ f$ を意味し、$g$ の左側の $f$ は $f \otimes g$ を意味します。
