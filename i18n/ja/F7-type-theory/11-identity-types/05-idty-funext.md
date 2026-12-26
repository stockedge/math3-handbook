---
title: 「機能拡張性」
---

ID タイプの機能拡張性は次のとおりです。
$$ \Pi f\,g{:}(\Pi x{:}A.\,B\,x).\,(\Pi x{:}A.\,\mathrm{Id}(f\,x, g\,x)) \to \mathrm{Id}(f, g). $$
逆は定理です。$p : \mathrm{Id}(f, g)$ から、@prop:idty-ap の項 $\mathrm{ap}_{\lambda h.\,h\,x}(p)$ は、各 $x$ の $f\,x$ から $g\,x$ へのパスになります。

この声明自体には、第 11.2 条の規則による証明はありません。ホフマンは、論文 [@hofmann1997] の中で、このギャップと、内包型理論に拡張原則を追加する方法を研究しました。 1 つの引数は正準性を使用します。公理のない理論では、恒等型の各閉項は $\mathrm{refl}$ に帰着します。 $\mathbb{N}$ の $f = \lambda n.\,n + 0$ と $g = \lambda n.\,0 + n$ に、2 番目の引数で再帰する加算を加えます。 $n$ の帰納法により、$\Pi n.\,\mathrm{Id}(f\,n, g\,n)$ の閉証明が得られます。関数拡張性が閉じた項である場合、$\mathrm{Id}(f, g)$ という閉じた項が得られ、したがって $\mathrm{refl}_f : \mathrm{Id}(f, g)$ と $f \equiv g$ になります。ただし、$f$ は $\lambda n.\,n$ に短縮され、$\lambda n.\,0 + n$ は別の正規形になります。

Leanは関数の拡張性を公理として採用しません。 @prop:sfq-funext-from-quot が示したように、F4 の商の型から定理 `funext` が証明され、Lean 4.36.0 は次のように報告しています。

```text
#print axioms funext
'funext' depends on axioms: [Quot.sound]
```

この証明は `Eq` の規則から来ているわけではありません。関数を商に移動します。ここで、`Quot.sound` は点ごとに等しい関数を等しくします。したがって、公理 `Quot.sound` は、ルールでは省略されている平等の拡張部分を Lean に追加します。

第 8 章では、この原則が 1 か所必要でした。 @def:indt-w-type の W タイプは各ノードに分岐関数を持ち、点的に等しい分岐を持つ 2 つのツリーは関数の拡張性によってのみ等しくなります。したがって、W 型としての ℕ のエンコードは、それ (@prop:indt-nat-w) とのみ等価であり、@thm:indt-w-initial の一意性の半分も同様です。セクション 11.6 では、一価公理が関数拡張性 (@thm:idty-ua-funext) を意味すると述べています。
