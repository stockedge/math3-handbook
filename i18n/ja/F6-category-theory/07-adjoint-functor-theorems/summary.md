---
title: 概要
---

- 制限を保存する関手には左随伴結合がある必要はありません。 $\mathsf{Ord}^{\mathrm{op}}$ から 1 つのオブジェクトを含む圏への関手と、完全なブール代数の忘却関手は、サイズの理由で失敗します (@sec:aft-question、@thm:aft-gaifman-hales)。
- 弱い初期セットを持つ完全なカテゴリには、積と結合イコライザー (@thm:aft-initial) による初期オブジェクトがあります。小さな完全なカテゴリは予約注文 (@thm:aft-freyd-preorder) です。
- $X$ の左随伴は、カンマ カテゴリ $(X \downarrow G)$ (@lem:aft-comma-initial) の初期オブジェクトであり、$G$ が制限を保持する (@lem:aft-comma-complete) ときに完了します。
- 一般的な随伴関手の定理: 完全圏の関手は、極限が保持され、解集合条件 (@thm:aft-general) が満たされる場合に、正確に左随伴関数を持ちます。ポセットの場合、これは @alg:aft-poset の式です。
- 生成されたオブジェクトのサイズの制限により、ソリューション セットが決まります。これにより、自由グループ、アベリアン化、自由モジュール (@prop:aft-free-group、@prop:aft-abelianization)、および密集合 $D$ (@prop:aft-stone-cech) を使用したハウスドルフ空間上の結合 $2^{2^{|D|}}$ による Stone-Čech 圧縮が得られます。
- 共分離セットを備えた完全で強力なカテゴリには、初期オブジェクト (@lem:aft-special-initial) があります。特別な随伴関手定理は次のとおりです。このようなカテゴリの関手は、極限を保持するときに正確に左随伴関数を持ちます (@thm:aft-special)。区間 $[0, 1]$ はコンパクト ハウスドルフ空間の共分離器であり、群には共分離集合 (@prop:aft-grp-no-coseparator) がありません。
- 完全なカテゴリ上の $\mathsf{Set}$ への関手は、制限が保持され、ある点 (@thm:aft-representable) に設定された解がある場合に正確に表現可能です。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $(X \downarrow G)$ | $X$ から関手 $G$ の値への射のカンマ カテゴリ | |
| $\operatorname{Sub}(X)$ |オブジェクト $X$ のサブオブジェクト | |
